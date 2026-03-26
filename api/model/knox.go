package model

import "time"

type KnoxResponse struct {
	Version string     `json:"version"`
	AES     SealStatus `json:"aes"`
	HMAC    SealStatus `json:"hmac"`
}

type SealStatus struct {
	IsSealed        bool       `json:"is_sealed"`
	SealedTimestamp *time.Time `json:"sealed_timestamp"`
	UnsealTimestamp *time.Time `json:"unseal_timestamp"`
}

//

type ActionKnoxUnseal struct {
	Name    string `json:"name" validate:"required"`
	Token   string `json:"token" validate:"required"`
	AESKey  string `json:"aes_key" validate:"required"`
	HMACKey string `json:"hmac_key" validate:"required"`
}

type ActionKnoxSeal struct {
	Name  string `json:"name" validate:"required"`
	Token string `json:"token" validate:"required"`
	AES   bool   `json:"aes" validate:"required"`
	HMAC  bool   `json:"hmac" validate:"required"`
}
