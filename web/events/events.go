// Author: Renatus Bernardo, Wolinet AI
package events

import "fmt"

type BuilderStatus struct {
	SessionID string `json:"session_id"`
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
}

func (e BuilderStatus) BroadcastOn() []string {
	return []string{fmt.Sprintf("private-session.%s", e.SessionID)}
}

type BuilderComplete struct {
	SessionID   string `json:"session_id"`
	ProjectID   string `json:"project_id"`
	TotalTokens int64  `json:"total_tokens"`
}

func (e BuilderComplete) BroadcastOn() []string {
	return []string{fmt.Sprintf("private-session.%s", e.SessionID)}
}

type UserNotification struct {
	UserID int64  `json:"user_id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func (e UserNotification) BroadcastOn() []string {
	return []string{fmt.Sprintf("private-App.Models.User.%d", e.UserID)}
}
