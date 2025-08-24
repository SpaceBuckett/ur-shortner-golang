package entities

type ShortURL struct {
	ID          string  `json:"id"`
	UserId      *string `json:"user_id,omitempty"`
	Code        string  `json:"code"`
	OriginalUrl string  `json:"original_url"`
	CreatedAt   string  `json:"created_at"`
	ExpiresAt   string  `json:"expires_at,omitempty"`
}
