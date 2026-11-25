package domain

import "time"

type SaveTeamDTO struct {
	TeamID     string        `json:"teamId,omitempty"`
	ClientUUID string        `json:"client_uuid,omitempty"`
	TeamName   string        `json:"teamName"`
	Slots      []SaveSlotDTO `json:"slots"`
}

type SaveSlotDTO struct {
	Pokemon struct {
		ID    string   `json:"id"`
		Name  string   `json:"name,omitempty"`
		Types []string `json:"types,omitempty"`
	} `json:"pokemon"`
	Ability string   `json:"ability"`
	Item    string   `json:"item"`
	Nature  string   `json:"nature"`
	Moves   []string `json:"moves"`
}

type Team struct {
	TeamID    []byte    `gorm:"column:TEAM_ID;primaryKey"`
	ProfileID []byte    `gorm:"column:PROFILE_ID"`
	TeamName  string    `gorm:"column:TEAM_NAME"`
	CreatedAt time.Time `gorm:"column:CREATED_AT;autoCreateTime"`
}

type TeamSlot struct {
	SlotID    []byte `gorm:"column:SLOT_ID;primaryKey"`
	TeamID    []byte `gorm:"column:TEAM_ID"`
	PokemonID []byte `gorm:"column:POKEMON_ID"`
	Ability   string `gorm:"column:ABILITY"`
	Item      string `gorm:"column:ITEM"`
	Nature    string `gorm:"column:NATURE"`
	Move1     string `gorm:"column:MOVE_1"`
	Move2     string `gorm:"column:MOVE_2"`
	Move3     string `gorm:"column:MOVE_3"`
	Move4     string `gorm:"column:MOVE_4"`
}
