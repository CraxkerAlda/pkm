package repository

import (
	"encoding/hex"
	"fmt"
	"pkm/backend/database"
	"pkm/backend/domain"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TeamQueryRepository struct {
	db *gorm.DB
}

func NewTeamQueryRepository() *TeamQueryRepository {
	return &TeamQueryRepository{db: database.DB}
}

// Obtiene el equipo completo formateado para el prompt de la IA
func (r *TeamQueryRepository) GetTeamDetailsForAI(teamIDStr string) (string, string, error) {
	cleanHex := strings.ReplaceAll(teamIDStr, "-", "")
	teamBin, err := hex.DecodeString(cleanHex)
	if err != nil {
		return "", "", err
	}

	var team domain.Team
	if err := r.db.Table("TEAMS").Where("TEAM_ID = ?", teamBin).First(&team).Error; err != nil {
		return "", "", err
	}

	type SlotDetail struct {
		PokeName string `gorm:"column:POKEMON_NAME"`
		Ability  string `gorm:"column:ABILITY"`
		Item     string `gorm:"column:ITEM"`
		Nature   string `gorm:"column:NATURE"`
		Move1    string `gorm:"column:MOVE_1"`
		Move2    string `gorm:"column:MOVE_2"`
		Move3    string `gorm:"column:MOVE_3"`
		Move4    string `gorm:"column:MOVE_4"`
	}

	var slots []SlotDetail
	qry := `
		SELECT 
			COALESCE(P.POKEMON_NAME, 'Desconocido') AS POKEMON_NAME,
			TS.ABILITY, TS.ITEM, TS.NATURE,
			TS.MOVE_1, TS.MOVE_2, TS.MOVE_3, TS.MOVE_4
		FROM TEAM_SLOTS TS
		LEFT JOIN POKEMON P ON TS.POKEMON_ID = P.POKEMON_ID
		WHERE TS.TEAM_ID = ?
	`
	if err := r.db.Raw(qry, teamBin).Scan(&slots).Error; err != nil {
		return "", "", err
	}

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("Nombre del Equipo: %s\n\n Integrantes del Set:\n", team.TeamName))

	for i, s := range slots {
		builder.WriteString(fmt.Sprintf("- Ranura %d: %s\n", i+1, s.PokeName))
		builder.WriteString(fmt.Sprintf("  Habilidad: %s\n", s.Ability))
		builder.WriteString(fmt.Sprintf("  Objeto: %s\n", s.Item))
		builder.WriteString(fmt.Sprintf("  Naturaleza: %s\n", s.Nature))
		builder.WriteString(fmt.Sprintf("  Movimientos: %s, %s, %s, %s\n\n", s.Move1, s.Move2, s.Move3, s.Move4))
	}

	return team.TeamName, builder.String(), nil
}

// Obtiene todos los equipos guardados del usuario de forma ultra segura
func (r *TeamQueryRepository) GetUserTeams(userIDStr string) ([]domain.SaveTeamDTO, error) {
	var userBin []byte
	parsedUUID, err := uuid.Parse(userIDStr)
	if err == nil {
		userBin = parsedUUID[:]
	} else {
		userBin = []byte(userIDStr)
	}

	type TeamRow struct {
		TeamUUIDStr string `gorm:"column:TEAM_UUID"`
		TeamName    string `gorm:"column:TEAM_NAME"`
	}

	var teamRows []TeamRow
	qryTeams := `
		SELECT 
			UUID_TO_CHAR(TEAM_ID) AS TEAM_UUID,
			TEAM_NAME
		FROM TEAMS
		WHERE PROFILE_ID = ?
	`
	if err := r.db.Raw(qryTeams, userBin).Scan(&teamRows).Error; err != nil {
		return nil, err
	}

	var response []domain.SaveTeamDTO

	for _, tRow := range teamRows {
		type SlotRow struct {
			PokeUUIDStr string `gorm:"column:POKE_UUID"`
			PokeName    string `gorm:"column:POKEMON_NAME"`
			Ability     string `gorm:"column:ABILITY"`
			Item        string `gorm:"column:ITEM"`
			Nature      string `gorm:"column:NATURE"`
			Move1       string `gorm:"column:MOVE_1"`
			Move2       string `gorm:"column:MOVE_2"`
			Move3       string `gorm:"column:MOVE_3"`
			Move4       string `gorm:"column:MOVE_4"`
		}

		var slotRows []SlotRow
		qrySlots := `
			SELECT 
				UUID_TO_CHAR(TS.POKEMON_ID) AS POKE_UUID,
				COALESCE(P.POKEMON_NAME, 'Pokémon') AS POKEMON_NAME,
				TS.ABILITY, TS.ITEM, TS.NATURE,
				TS.MOVE_1, TS.MOVE_2, TS.MOVE_3, TS.MOVE_4
			FROM TEAM_SLOTS TS
			LEFT JOIN POKEMON P ON TS.POKEMON_ID = P.POKEMON_ID
			WHERE TS.TEAM_ID = CHAR_TO_UUID(?)
		`
		r.db.Raw(qrySlots, tRow.TeamUUIDStr).Scan(&slotRows)

		var slotDTOs []domain.SaveSlotDTO
		for _, s := range slotRows {
			slotDTO := domain.SaveSlotDTO{
				Ability: s.Ability,
				Item:    s.Item,
				Nature:  s.Nature,
				Moves:   []string{s.Move1, s.Move2, s.Move3, s.Move4},
			}
			slotDTO.Pokemon.ID = s.PokeUUIDStr
			slotDTO.Pokemon.Name = s.PokeName

			slotDTOs = append(slotDTOs, slotDTO)
		}

		response = append(response, domain.SaveTeamDTO{
			TeamID:   tRow.TeamUUIDStr,
			TeamName: tRow.TeamName,
			Slots:    slotDTOs,
		})
	}

	return response, nil
}
