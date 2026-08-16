package domain

import "unicode/utf8"

const minRejectReasonLength = 10
const minSecondRejectReasonLength = 50

func ValidateRejectReason(reason string) error {
    if reason == "" {
        return ErrRejectReasonRequired
    }
    if utf8.RuneCountInString(reason) < minRejectReasonLength {
        return ErrRejectReasonTooShort
    }

    return nil
}

func ValidateSecondRejectReason(reason string) error {
    if reason == "" {
        return nil
    }
    if utf8.RuneCountInString(reason) < minSecondRejectReasonLength {
        return ErrSecondRejectReasonTooShort
    }

    return nil
}
