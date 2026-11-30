package ofx

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Transaction represents a parsed OFX statement transaction.
type Transaction struct {
	FITID       string
	Date        time.Time
	Amount      float64 // absolute value
	Type        string  // INCOME or EXPENSE
	Description string
	TRNTYPE     string
}

var (
	sgmlTagRegex   = regexp.MustCompile(`(?i)<([A-Z0-9.]+)>([^<\r\n]*)`)
	stmtTrnRegex   = regexp.MustCompile(`(?is)<STMTTRN>(.*?)</STMTTRN>`)
	headerEndRegex = regexp.MustCompile(`(?i)<OFX>`)
)

// Parse parses OFX 1.x (SGML) or OFX 2.x (XML) content into transactions.
func Parse(data []byte) ([]Transaction, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("empty OFX file")
	}

	content := string(trimmed)
	if strings.Contains(strings.ToUpper(content), "<?XML") || looksLikeXML(content) {
		txs, err := parseXML(trimmed)
		if err == nil && len(txs) > 0 {
			return txs, nil
		}
		// Fall through to SGML if XML parse yields nothing useful
	}

	return parseSGML(content)
}

func looksLikeXML(content string) bool {
	upper := strings.ToUpper(content)
	return strings.Contains(upper, "<OFX>") && strings.Contains(upper, "</OFX>") &&
		strings.Contains(upper, "</STMTTRN>")
}

func parseXML(data []byte) ([]Transaction, error) {
	type xmlTxn struct {
		TRNTYPE string `xml:"TRNTYPE"`
		DTPOSTED string `xml:"DTPOSTED"`
		TRNAMT  string `xml:"TRNAMT"`
		FITID   string `xml:"FITID"`
		NAME    string `xml:"NAME"`
		MEMO    string `xml:"MEMO"`
	}
	type xmlDoc struct {
		XMLName xml.Name `xml:"OFX"`
		Txns    []xmlTxn `xml:"BANKMSGSRSV1>STMTTRNRS>STMTRS>BANKTRANLIST>STMTTRN"`
		TxnsCC  []xmlTxn `xml:"CREDITCARDMSGSRSV1>CCSTMTTRNRS>CCSTMTRS>BANKTRANLIST>STMTTRN"`
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = false
	decoder.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		return input, nil
	}

	var doc xmlDoc
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("failed to parse OFX XML: %w", err)
	}

	raw := append(doc.Txns, doc.TxnsCC...)
	if len(raw) == 0 {
		return nil, fmt.Errorf("no transactions found in OFX XML")
	}

	result := make([]Transaction, 0, len(raw))
	for _, t := range raw {
		tx, err := buildTransaction(t.FITID, t.DTPOSTED, t.TRNAMT, t.TRNTYPE, t.NAME, t.MEMO)
		if err != nil {
			continue
		}
		result = append(result, tx)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no valid transactions found in OFX XML")
	}
	return result, nil
}

func parseSGML(content string) ([]Transaction, error) {
	// Strip OFX header (before <OFX>)
	if loc := headerEndRegex.FindStringIndex(content); loc != nil {
		content = content[loc[0]:]
	}

	blocks := stmtTrnRegex.FindAllStringSubmatch(content, -1)
	if len(blocks) == 0 {
		// Some files omit closing </STMTTRN>; split by opening tags
		parts := strings.Split(content, "<STMTTRN>")
		if len(parts) <= 1 {
			parts = strings.Split(strings.ToUpper(content), "<STMTTRN>")
			// rebuild using original case is hard; try case-insensitive split
			reOpen := regexp.MustCompile(`(?i)<STMTTRN>`)
			idxs := reOpen.FindAllStringIndex(content, -1)
			if len(idxs) == 0 {
				return nil, fmt.Errorf("no STMTTRN blocks found in OFX file")
			}
			for i, idx := range idxs {
				start := idx[1]
				end := len(content)
				if i+1 < len(idxs) {
					end = idxs[i+1][0]
				}
				blocks = append(blocks, []string{"", content[start:end]})
			}
		} else {
			for i := 1; i < len(parts); i++ {
				blocks = append(blocks, []string{"", parts[i]})
			}
		}
	}

	result := make([]Transaction, 0, len(blocks))
	for _, block := range blocks {
		fields := parseSGMLFields(block[1])
		tx, err := buildTransaction(
			fields["FITID"],
			fields["DTPOSTED"],
			fields["TRNAMT"],
			fields["TRNTYPE"],
			fields["NAME"],
			fields["MEMO"],
		)
		if err != nil {
			continue
		}
		result = append(result, tx)
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no valid transactions found in OFX file")
	}
	return result, nil
}

func parseSGMLFields(block string) map[string]string {
	fields := make(map[string]string)
	matches := sgmlTagRegex.FindAllStringSubmatch(block, -1)
	for _, m := range matches {
		tag := strings.ToUpper(m[1])
		val := strings.TrimSpace(m[2])
		if val != "" {
			fields[tag] = val
		}
	}
	return fields
}

func buildTransaction(fitid, dtposted, trnamt, trntype, name, memo string) (Transaction, error) {
	fitid = strings.TrimSpace(fitid)
	if fitid == "" {
		return Transaction{}, fmt.Errorf("missing FITID")
	}

	date, err := parseOFXDate(dtposted)
	if err != nil {
		return Transaction{}, err
	}

	amountRaw, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(trnamt), ",", "."), 64)
	if err != nil {
		return Transaction{}, fmt.Errorf("invalid TRNAMT: %s", trnamt)
	}
	if amountRaw == 0 {
		return Transaction{}, fmt.Errorf("zero amount")
	}

	txType := "EXPENSE"
	if amountRaw > 0 {
		txType = "INCOME"
	}
	// CREDIT/DEP usually income even if some banks send absolute amounts with TRNTYPE
	upperType := strings.ToUpper(strings.TrimSpace(trntype))
	switch upperType {
	case "CREDIT", "DEP", "DIRECTDEP", "INT", "DIV":
		if amountRaw < 0 {
			amountRaw = -amountRaw
		}
		txType = "INCOME"
	case "DEBIT", "ATM", "POS", "XFER", "PAYMENT", "CASH", "CHECK":
		if amountRaw > 0 && upperType != "XFER" {
			// keep sign-based; many BR banks use signed TRNAMT
		}
		if amountRaw < 0 {
			txType = "EXPENSE"
		}
	}

	desc := strings.TrimSpace(memo)
	if desc == "" {
		desc = strings.TrimSpace(name)
	}
	if desc == "" {
		desc = "Transação OFX"
	}
	desc = sanitizeDescription(desc)

	return Transaction{
		FITID:       fitid,
		Date:        date,
		Amount:      math.Abs(amountRaw),
		Type:        txType,
		Description: desc,
		TRNTYPE:     upperType,
	}, nil
}

func parseOFXDate(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, fmt.Errorf("missing DTPOSTED")
	}
	// Formats: YYYYMMDD, YYYYMMDDHHMMSS, YYYYMMDDHHMMSS.XXX[-timezone]
	if idx := strings.IndexAny(raw, "[+-"); idx > 0 {
		raw = raw[:idx]
	}
	if dot := strings.Index(raw, "."); dot > 0 {
		raw = raw[:dot]
	}
	layouts := []string{"20060102150405", "20060102"}
	for _, layout := range layouts {
		if len(raw) >= len(layout) {
			if t, err := time.Parse(layout, raw[:len(layout)]); err == nil {
				return t, nil
			}
		}
	}
	return time.Time{}, fmt.Errorf("invalid DTPOSTED: %s", raw)
}

func sanitizeDescription(desc string) string {
	desc = strings.Join(strings.Fields(desc), " ")
	runes := []rune(desc)
	if len(runes) > 500 {
		desc = string(runes[:500])
	}
	if len([]rune(desc)) < 3 {
		desc = desc + "..."
	}
	return desc
}

// SuggestCategoryName derives a category suggestion from a transaction description.
func SuggestCategoryName(description string) string {
	desc := strings.TrimSpace(description)
	if desc == "" {
		return "Geral"
	}
	// Take first meaningful tokens (up to ~40 chars)
	words := strings.Fields(desc)
	var parts []string
	length := 0
	for _, w := range words {
		clean := strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '\'' {
				return r
			}
			return -1
		}, w)
		if clean == "" {
			continue
		}
		parts = append(parts, clean)
		length += len([]rune(clean)) + 1
		if length >= 40 || len(parts) >= 4 {
			break
		}
	}
	name := strings.Join(parts, " ")
	if len([]rune(name)) < 2 {
		return "Geral"
	}
	if len([]rune(name)) > 100 {
		name = string([]rune(name)[:100])
	}
	return name
}

// NormalizeForMatch normalizes text for category matching.
func NormalizeForMatch(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.Join(strings.Fields(s), " ")
	return s
}
