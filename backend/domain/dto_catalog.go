package domain

// Representa la estructura del movimiento dentro del JSON final
type MoveUsage struct {
	MoveName     string  `gorm:"column:MOVE" json:"name"`
	PercentUsage float64 `gorm:"column:PERCENT_USAGE" json:"usagePercent"`
}

type PokemonCatalogItem struct {
	PokemonID        string      `json:"pokemonId"`
	PokemonName      string      `json:"pokemonName"`
	TypingOne        string      `json:"typingOne"`
	TypingTwo        string      `json:"typingTwo"`
	RawCount         int         `json:"rawCount"`
	ViabilityCeiling float64     `json:"viabilityCeiling"`
	TopMoves         []MoveUsage `gorm:"-" json:"topMoves"`
}
