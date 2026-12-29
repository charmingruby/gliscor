package model

type Request struct {
	TenantID string
	ClientID string
	Key      string
	Command  Command
}
