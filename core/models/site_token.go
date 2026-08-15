package models

type SiteToken struct {
	Token  string `json:"token"`
	UserID int    `json:"user_id"`
}
