package domain

type DecisionRequest struct {
	UserID  string `json:"user_id"`
	Channel string `json:"channel"`
}

type Profile struct {
	UserID      string
	RiskScore   int
	DeviceTrust string
}

type DecisionResult struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}
