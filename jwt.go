package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

var encoding = base64.RawURLEncoding

// createToken makes a signed HS256 JWT for local testing.
func createToken(subject, secret string) string {
	now := time.Now()
	header := encoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims, _ := json.Marshal(map[string]any{
		"sub": subject,
		"iat": now.Unix(),
		"exp": now.Add(time.Hour).Unix(),
	})
	payload := encoding.EncodeToString(claims)
	message := header + "." + payload
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))
	return message + "." + encoding.EncodeToString(mac.Sum(nil))
}

// validToken verifies the JWT signature, algorithm, and expiry.
func validToken(token, secret string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || len(token) > 4096 {
		return false
	}

	headerBytes, err := encoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if json.Unmarshal(headerBytes, &header) != nil || header.Alg != "HS256" {
		return false
	}

	signature, err := encoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return false
	}

	payloadBytes, err := encoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	var claims struct {
		Sub string `json:"sub"`
		Exp int64  `json:"exp"`
		Nbf int64  `json:"nbf"`
	}
	if json.Unmarshal(payloadBytes, &claims) != nil {
		return false
	}
	now := time.Now().Unix()
	return claims.Sub != "" && claims.Exp > now && claims.Nbf <= now
}
