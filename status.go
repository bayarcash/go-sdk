package bayarcash

// FPX transaction status codes.
const (
	FpxStatusNew       = 0
	FpxStatusPending   = 1
	FpxStatusFailed    = 2
	FpxStatusSuccess   = 3
	FpxStatusCancelled = 4
)

// FpxStatusText returns the human-readable label for an FPX transaction status
// code, or "UNKNOWN STATUS" when the code is not recognised.
func FpxStatusText(code int) string {
	switch code {
	case FpxStatusNew:
		return "New"
	case FpxStatusPending:
		return "Pending"
	case FpxStatusCancelled:
		return "Cancelled"
	case FpxStatusSuccess:
		return "Successful"
	case FpxStatusFailed:
		return "Failed"
	default:
		return "UNKNOWN STATUS"
	}
}

// FPX Direct Debit status codes.
const (
	DirectDebitStatusNew                    = 0
	DirectDebitStatusWaitingApproval        = 1
	DirectDebitStatusFailedBankVerification = 2
	DirectDebitStatusActive                 = 3
	DirectDebitStatusTerminated             = 4
	DirectDebitStatusApproved               = 5
	DirectDebitStatusRejected               = 6
	DirectDebitStatusCancelled              = 7
	DirectDebitStatusError                  = 8
)

// DirectDebitStatusText returns the human-readable label for an FPX Direct Debit
// status code, or "UNKNOWN STATUS" when the code is not recognised.
func DirectDebitStatusText(code int) string {
	switch code {
	case DirectDebitStatusNew:
		return "New"
	case DirectDebitStatusWaitingApproval:
		return "Waiting Approval"
	case DirectDebitStatusFailedBankVerification:
		return "Bank Verification Failed"
	case DirectDebitStatusApproved:
		return "Approved"
	case DirectDebitStatusRejected:
		return "Rejected"
	case DirectDebitStatusCancelled:
		return "Cancelled"
	case DirectDebitStatusError:
		return "Error"
	case DirectDebitStatusActive:
		return "Active"
	case DirectDebitStatusTerminated:
		return "Terminated"
	default:
		return "UNKNOWN STATUS"
	}
}

// DirectDebitApplicationTypeText returns the label for an application type code
// ("01", "02", "03"), or an empty string for an unrecognised value.
func DirectDebitApplicationTypeText(applicationType string) string {
	switch applicationType {
	case ApplicationTypeEnrolment:
		return "Enrollment"
	case ApplicationTypeMaintenance:
		return "Maintenance"
	case ApplicationTypeTermination:
		return "Termination"
	default:
		return ""
	}
}

// DirectDebitFrequencyModeText returns the label for a frequency mode code
// ("DL", "WK", "MT", "YR"), or an empty string for an unrecognised value.
func DirectDebitFrequencyModeText(frequencyMode string) string {
	switch frequencyMode {
	case FrequencyModeDaily:
		return "Daily"
	case FrequencyModeWeekly:
		return "Weekly"
	case FrequencyModeMonthly:
		return "Monthly"
	case FrequencyModeYearly:
		return "Yearly"
	default:
		return ""
	}
}

// DuitNow DOBW transaction status codes.
const (
	DobwStatusNew       = 0
	DobwStatusPending   = 1
	DobwStatusFailed    = 2
	DobwStatusSuccess   = 3
	DobwStatusCancelled = 4
)

// DobwStatusText returns the human-readable label for a DuitNow DOBW status
// code, or "UNKNOWN STATUS" when the code is not recognised.
func DobwStatusText(code int) string {
	switch code {
	case DobwStatusNew:
		return "New"
	case DobwStatusPending:
		return "Pending"
	case DobwStatusCancelled:
		return "Cancelled"
	case DobwStatusSuccess:
		return "Successful"
	case DobwStatusFailed:
		return "Failed"
	default:
		return "UNKNOWN STATUS"
	}
}
