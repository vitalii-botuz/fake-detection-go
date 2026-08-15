package models

type Check struct {
	ID          int    `json:"id"`
	UserID      int    `json:"user_id"`
	UserInput   string `json:"user_input"`
	CheckResult string `json:"check_result"`
}
