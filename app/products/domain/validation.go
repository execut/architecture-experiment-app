package domain

import "unicode/utf8"

const minRejectReasonLength = 10

func ValidateRejectReason(reason string) error {
    if reason == "" {
        return ErrRejectReasonRequired
    }
    if utf8.RuneCountInString(reason) < minRejectReasonLength {
        return ErrRejectReasonTooShort
    }

    return nil
}
