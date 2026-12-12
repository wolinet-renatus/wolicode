// Author: Renatus Bernardo, Wolinet AI
package models

import "time"

type ReferralCode struct {
	ID               int64     `json:"id"`
	UserID           int64     `json:"user_id"`
	Code             string    `json:"code"`
	Slug             *string   `json:"slug"`
	IsActive         bool      `json:"is_active" db:",default"`
	TotalClicks      int64     `json:"total_clicks" db:",default"`
	TotalSignups     int64     `json:"total_signups" db:",default"`
	TotalConversions int64     `json:"total_conversions" db:",default"`
	TotalEarnings    float64   `json:"total_earnings" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Referral struct {
	ID               int64      `json:"id"`
	ReferrerID       int64      `json:"referrer_id"`
	RefereeID        int64      `json:"referee_id"`
	ReferralCodeID   int64      `json:"referral_code_id"`
	Status           string     `json:"status" db:",default"`
	IPAddress        *string    `json:"ip_address"`
	UserAgent        *string    `json:"user_agent"`
	ConvertedAt      *time.Time `json:"converted_at"`
	CreditedAt       *time.Time `json:"credited_at"`
	TransactionID    *int64     `json:"transaction_id"`
	CommissionAmount *float64   `json:"commission_amount"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type ReferralCreditTransaction struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	ReferralID   *int64    `json:"referral_id"`
	Amount       float64   `json:"amount"`
	BalanceAfter float64   `json:"balance_after"`
	Type         string    `json:"type"`
	Description  *string   `json:"description"`
	Metadata     *string   `json:"metadata"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
