package domain

type NoteDTO struct {
	ID         string `json:"id,omitempty"`
	ClientUUID string `json:"client_uuid,omitempty"`
	Text       string `json:"text"`
}
