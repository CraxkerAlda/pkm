package repository

import (
	"errors"
	"pkm/backend/database"
	"pkm/backend/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TeamRepository struct {
	db *gorm.DB
}

func NewTeamRepository() *TeamRepository {
	return &TeamRepository{db: database.DB}
}

func (r *TeamRepository) SaveTeam(dto domain.SaveTeamDTO, userIDStr string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Convertimos el string de la sesión del usuario a un objeto UUID real para extraer sus 16 bytes puros []byte
		parsedUserUUID, err := uuid.Parse(userIDStr)
		var userBin []byte
		if err != nil {
			// Si el string viene corrupto o en formato raw de bytes inyectado como texto,
			// extraemos los bytes crudos directamente para que Firebird lo acepte
			userBin = []byte(userIDStr)
		} else {
			userBin = parsedUserUUID[:]
		}

		// El UUID del cliente es también la clave estable del equipo offline.
		// Así, repetir la misma operación después de un timeout no crea duplicados.
		teamUUID := dto.ClientUUID
		if _, err := uuid.Parse(teamUUID); err != nil {
			teamUUID = uuid.New().String()
		}
		var existing int
		if err := tx.Raw(`
			SELECT COUNT(*) FROM TEAMS
			WHERE TEAM_ID = CHAR_TO_UUID(?) AND PROFILE_ID = ?
		`, teamUUID, userBin).Scan(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			return nil
		}

		// Insertar Cabecera: TEAM_ID usa CHAR_TO_UUID, pero PROFILE_ID recibe los bytes limpios directos
		qryTeam := `
			INSERT INTO TEAMS (TEAM_ID, PROFILE_ID, TEAM_NAME)
			VALUES (CHAR_TO_UUID(?), ?, ?)
		`
		if err := tx.Exec(qryTeam, teamUUID, userBin, dto.TeamName).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return nil
			}
			return err
		}

		return insertTeamSlots(tx, teamUUID, dto.Slots)
	})
}

func (r *TeamRepository) UpdateTeam(teamID string, dto domain.SaveTeamDTO, userIDStr string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		userBin := userBytes(userIDStr)
		result := tx.Exec(`
			UPDATE TEAMS SET TEAM_NAME = ?
			WHERE TEAM_ID = CHAR_TO_UUID(?) AND PROFILE_ID = ?
		`, dto.TeamName, teamID, userBin)
		if result.Error != nil || result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Exec(`DELETE FROM TEAM_SLOTS WHERE TEAM_ID = CHAR_TO_UUID(?)`, teamID).Error; err != nil {
			return err
		}
		return insertTeamSlots(tx, teamID, dto.Slots)
	})
}

func (r *TeamRepository) DeleteTeam(teamID string, userIDStr string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var owned int
		if err := tx.Raw(`
			SELECT COUNT(*) FROM TEAMS
			WHERE TEAM_ID = CHAR_TO_UUID(?) AND PROFILE_ID = ?
		`, teamID, userBytes(userIDStr)).Scan(&owned).Error; err != nil {
			return err
		}
		if owned == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Exec(`DELETE FROM TEAM_SLOTS WHERE TEAM_ID = CHAR_TO_UUID(?)`, teamID).Error; err != nil {
			return err
		}
		return tx.Exec(`DELETE FROM TEAMS WHERE TEAM_ID = CHAR_TO_UUID(?)`, teamID).Error
	})
}

func userBytes(userIDStr string) []byte {
	parsed, err := uuid.Parse(userIDStr)
	if err != nil {
		return []byte(userIDStr)
	}
	return parsed[:]
}

func insertTeamSlots(tx *gorm.DB, teamUUID string, slots []domain.SaveSlotDTO) error {
	for _, slotDTO := range slots {
		if slotDTO.Pokemon.ID == "" {
			continue
		}
		moves := make([]string, 4)
		for i, moveName := range slotDTO.Moves {
			if i < len(moves) {
				moves[i] = moveName
			}
		}
		if err := tx.Exec(`
			INSERT INTO TEAM_SLOTS (
				SLOT_ID, TEAM_ID, POKEMON_ID, ABILITY, ITEM, NATURE,
				MOVE_1, MOVE_2, MOVE_3, MOVE_4
			) VALUES (
				CHAR_TO_UUID(?), CHAR_TO_UUID(?), CHAR_TO_UUID(?), ?, ?, ?, ?, ?, ?, ?
			)`, uuid.New().String(), teamUUID, slotDTO.Pokemon.ID,
			slotDTO.Ability, slotDTO.Item, slotDTO.Nature,
			moves[0], moves[1], moves[2], moves[3]).Error; err != nil {
			return err
		}
	}
	return nil
}
