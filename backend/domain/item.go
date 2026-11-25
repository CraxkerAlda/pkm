package domain

type Item struct {
	ItemID       string  `gorm:"column:ITEM_ID;primaryKey" json:"itemId"`
	Item         string  `gorm:"column:ITEM" json:"item"`
	PercentUsage float64 `gorm:"column:PERCENT_USAGE" json:"percentUsage"`
}
