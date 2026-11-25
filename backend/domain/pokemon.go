package domain

type Pokemon struct {
	PokemonID   string `gorm:"column:POKEMON_ID;primaryKey"`
	PokemonName string `gorm:"column:POKEMON_NAME"`
}
