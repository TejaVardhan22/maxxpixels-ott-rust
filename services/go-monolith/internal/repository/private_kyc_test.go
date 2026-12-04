package repository

import "testing"

func TestKYCListRedactsBothFieldAliases(t *testing.T) {
	row := NormalizeRow(map[string]interface{}{
		"id": 5, "pan_number": "test-pan", "aadhaar_number": "test-aadhaar",
		"bank_account_number": "test-account", "kyc_token": "test-token", "pan_doc_url": "test-link",
	})
	redactKYC(row, false)
	for _, key := range []string{"pan_number", "panNumber", "aadhaar_number", "aadhaarNumber", "bank_account_number", "bankAccountNumber", "kyc_token", "kycToken", "pan_doc_url", "panDocUrl"} {
		if _, ok := row[key]; ok {
			t.Errorf("private field %s escaped response redaction", key)
		}
	}
	if row["id"] != 5 || row["hasAadhaar"] != true || row["hasPan"] != true || row["hasBankAccount"] != true {
		t.Fatalf("response lost KYC status information: %v", row)
	}
}
