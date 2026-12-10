package seeders

import (
	"log"
	"strconv"

	"github.com/sena/cdattg-web-golang/authz"
	"github.com/sena/cdattg-web-golang/models"
	"gorm.io/gorm"
)

// RunSyncInstructorRolesSeeder alinea el rol INSTRUCTOR con instructors.status.
func RunSyncInstructorRolesSeeder(db *gorm.DB) error {
	log.Println("Ejecutando SyncInstructorRolesSeeder...")
	var instructores []models.Instructor
	if err := db.Where("deleted_at IS NULL").Find(&instructores).Error; err != nil {
		return err
	}
	if len(instructores) == 0 {
		return nil
	}
	e, err := authz.GetEnforcer(db)
	if err != nil {
		return err
	}
	estadoPorPersona := make(map[uint]bool, len(instructores))
	personaIDs := make([]uint, 0, len(instructores))
	for i := range instructores {
		estadoPorPersona[instructores[i].PersonaID] = instructores[i].Status
		personaIDs = append(personaIDs, instructores[i].PersonaID)
	}
	var users []models.User
	if err := db.Where("persona_id IN ?", personaIDs).Find(&users).Error; err != nil {
		return err
	}

	for _, user := range users {
		if user.PersonaID == nil {
			continue
		}
		sub := strconv.FormatUint(uint64(user.ID), 10)
		if skipExclusiveModuleUser(e, sub) {
			continue
		}
		if estadoPorPersona[*user.PersonaID] {
			_, _ = authz.AddRoleForUser(e, sub, "INSTRUCTOR")
			continue
		}
		_, _ = e.DeleteRoleForUser(sub, "INSTRUCTOR")
	}
	_ = e.SavePolicy()
	log.Println("SyncInstructorRolesSeeder completado.")
	return nil
}
