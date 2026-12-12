// Author: Renatus Bernardo, Wolinet AI
package models

import "time"

type Subscription struct {
	ID                     int64      `json:"id"`
	UserID                 int64      `json:"user_id"`
	PlanID                 int64      `json:"plan_id"`
	Status                 string     `json:"status" db:",default"`
	Amount                 float64    `json:"amount" db:",default"`
	PaymentMethod          *string    `json:"payment_method"`
	ExternalSubscriptionID *string    `json:"external_subscription_id"`
	BillingInfo            *string    `json:"billing_info"`
	ApprovedBy             *int64     `json:"approved_by"`
	ApprovedAt             *time.Time `json:"approved_at"`
	AdminNotes             *string    `json:"admin_notes"`
	PaymentProof           *string    `json:"payment_proof"`
	StartsAt               *time.Time `json:"starts_at"`
	RenewalAt              *time.Time `json:"renewal_at"`
	EndsAt                 *time.Time `json:"ends_at"`
	CancelledAt            *time.Time `json:"cancelled_at"`
	Metadata               *string    `json:"metadata"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
	Plan *Plan `json:"plan,omitzero" model:"belongs_to"`
}

type Transaction struct {
	ID                    int64     `json:"id"`
	TransactionID         string    `json:"transaction_id"`
	ExternalTransactionID *string   `json:"external_transaction_id"`
	UserID                int64     `json:"user_id"`
	SubscriptionID        *int64    `json:"subscription_id"`
	Amount                float64   `json:"amount"`
	Currency              string    `json:"currency" db:",default"`
	Status                string    `json:"status"`
	Type                  string    `json:"type"`
	PaymentMethod         string    `json:"payment_method"`
	TransactionDate       time.Time `json:"transaction_date"`
	Metadata              *string   `json:"metadata"`
	ProcessedBy           *int64    `json:"processed_by"`
	Notes                 *string   `json:"notes"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type Plugin struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Type        string    `json:"type"`
	Class       string    `json:"class"`
	Version     string    `json:"version"`
	Status      string    `json:"status" db:",default"`
	Config      *string   `json:"config"`
	Metadata    *string   `json:"metadata"`
	Migrations  *string   `json:"migrations"`
	InstalledAt time.Time `json:"installed_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
