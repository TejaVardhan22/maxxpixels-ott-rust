package repository

// redactKYC removes private values from normalized rows. Admin detail pages may
// retain document references, which are served through the private file handler.
func redactKYC(row map[string]interface{}, keepDocuments bool) map[string]interface{} {
	for _, field := range []struct {
		flag string
		keys []string
	}{
		{"hasAadhaar", []string{"aadharNumber", "aadhaarNumber"}},
		{"hasPan", []string{"panNumber"}},
		{"hasGst", []string{"gstNumber"}},
		{"hasBankAccount", []string{"bankAccountNumber", "accountNumber"}},
	} {
		for _, key := range field.keys {
			if value := row[key]; value != nil && value != "" {
				row[field.flag] = true
			}
			delete(row, key)
			delete(row, CamelToSnake(key))
		}
	}
	for _, key := range []string{"kycToken", "collectToken", "passwordHash", "bankIfsc", "bankIfscCode", "ifscCode", "bankName",
		"bankAccountHolder", "bankAccountPayoutId", "taxId", "studioRegistrationNumber", "agreementSignedName"} {
		delete(row, key)
		delete(row, CamelToSnake(key))
	}
	if !keepDocuments {
		for _, key := range []string{"aadharDocUrl", "aadhaarDocUrl", "aadharBackDocUrl", "panDocUrl", "gstDocUrl", "bankDocUrl",
			"aadhaarDocLink", "panDocLink", "bankChequeLink", "agreementUrl", "signedAgreementUrl"} {
			delete(row, key)
			delete(row, CamelToSnake(key))
		}
	}
	return row
}
