package domain

type Ability struct {
	AbilityID    string  `gorm:"column:ABILITY_ID" json:"abilityId"`
	Ability      string  `gorm:"column:ABILITY" json:"ability"`
	PercentUsage float64 `gorm:"column:PERCENT_USAGE" json:"percentUsage"`
}
