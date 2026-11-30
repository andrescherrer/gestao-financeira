package ofx

import (
	"testing"
)

func TestParseSGML(t *testing.T) {
	data := []byte(`OFXHEADER:100
DATA:OFXSGML
VERSION:102

<OFX>
<BANKMSGSRSV1>
<STMTTRNRS>
<STMTRS>
<BANKTRANLIST>
<STMTTRN>
<TRNTYPE>DEBIT
<DTPOSTED>20250115120000
<TRNAMT>-45.90
<FITID>ABC123
<MEMO>PADARIA CENTRAL
</STMTTRN>
<STMTTRN>
<TRNTYPE>CREDIT
<DTPOSTED>20250120
<TRNAMT>1500.00
<FITID>XYZ789
<NAME>SALARIO EMPRESA
</STMTTRN>
</BANKTRANLIST>
</STMTRS>
</STMTTRNRS>
</BANKMSGSRSV1>
</OFX>
`)

	txs, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(txs) != 2 {
		t.Fatalf("expected 2 transactions, got %d", len(txs))
	}

	if txs[0].FITID != "ABC123" {
		t.Errorf("expected FITID ABC123, got %s", txs[0].FITID)
	}
	if txs[0].Type != "EXPENSE" {
		t.Errorf("expected EXPENSE, got %s", txs[0].Type)
	}
	if txs[0].Amount != 45.90 {
		t.Errorf("expected amount 45.90, got %f", txs[0].Amount)
	}
	if txs[0].Description != "PADARIA CENTRAL" {
		t.Errorf("unexpected description: %s", txs[0].Description)
	}
	if txs[0].Date.Format("2006-01-02") != "2025-01-15" {
		t.Errorf("unexpected date: %s", txs[0].Date)
	}

	if txs[1].Type != "INCOME" {
		t.Errorf("expected INCOME, got %s", txs[1].Type)
	}
	if txs[1].Amount != 1500.00 {
		t.Errorf("expected amount 1500, got %f", txs[1].Amount)
	}
}

func TestParseXML(t *testing.T) {
	data := []byte(`<?xml version="1.0"?>
<OFX>
  <BANKMSGSRSV1>
    <STMTTRNRS>
      <STMTRS>
        <BANKTRANLIST>
          <STMTTRN>
            <TRNTYPE>DEBIT</TRNTYPE>
            <DTPOSTED>20250301</DTPOSTED>
            <TRNAMT>-10.00</TRNAMT>
            <FITID>XML001</FITID>
            <MEMO>Uber Trip</MEMO>
          </STMTTRN>
        </BANKTRANLIST>
      </STMTRS>
    </STMTTRNRS>
  </BANKMSGSRSV1>
</OFX>
`)

	txs, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse XML failed: %v", err)
	}
	if len(txs) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(txs))
	}
	if txs[0].FITID != "XML001" || txs[0].Type != "EXPENSE" {
		t.Fatalf("unexpected tx: %+v", txs[0])
	}
}

func TestSuggestCategoryName(t *testing.T) {
	name := SuggestCategoryName("PADARIA CENTRAL LTDA 123")
	if name == "" || len(name) < 2 {
		t.Fatalf("unexpected suggestion: %q", name)
	}
}

func TestNormalizeForMatch(t *testing.T) {
	if NormalizeForMatch("  Padaria  Central ") != "padaria central" {
		t.Fatalf("normalize failed")
	}
}
