package repositories

import (
	"errors"
	"strings"

	"github.com/sena/cdattg-web-golang/database"
	"github.com/sena/cdattg-web-golang/models"
	"gorm.io/gorm"
)

// ErrCorreoRepetido sale cuando la dirección ya está en la lista.
var ErrCorreoRepetido = errors.New("ese correo ya está en la lista")

type InformeSemanalRepository interface {
	ListarCorreos() ([]models.InformeSemanalCorreo, error)
	CrearCorreo(correo string) (*models.InformeSemanalCorreo, error)
	ActualizarCorreo(id uint, correo string) (*models.InformeSemanalCorreo, error)
	EliminarCorreo(id uint) error
	ReservarEnvio(semanaLunes string) (bool, error)
	CerrarEnvio(semanaLunes string, destinatarios int) error
	SoltarEnvio(semanaLunes string) error
	UltimoEnvio() (*models.InformeSemanalEnvio, error)
}

type informeSemanalRepository struct {
	db *gorm.DB
}

func NewInformeSemanalRepository() InformeSemanalRepository {
	return &informeSemanalRepository{db: database.GetDB()}
}

func (r *informeSemanalRepository) ListarCorreos() ([]models.InformeSemanalCorreo, error) {
	var filas []models.InformeSemanalCorreo
	err := r.db.Order("correo asc").Find(&filas).Error
	return filas, err
}

func (r *informeSemanalRepository) CrearCorreo(correo string) (*models.InformeSemanalCorreo, error) {
	if err := r.rechazarRepetido(correo, 0); err != nil {
		return nil, err
	}
	fila := &models.InformeSemanalCorreo{Correo: correo}
	if err := r.db.Create(fila).Error; err != nil {
		if esClaveRepetida(err) {
			return nil, ErrCorreoRepetido
		}
		return nil, err
	}
	return fila, nil
}

func (r *informeSemanalRepository) ActualizarCorreo(id uint, correo string) (*models.InformeSemanalCorreo, error) {
	if err := r.rechazarRepetido(correo, id); err != nil {
		return nil, err
	}
	var fila models.InformeSemanalCorreo
	if err := r.db.First(&fila, id).Error; err != nil {
		return nil, err
	}
	fila.Correo = correo
	if err := r.db.Save(&fila).Error; err != nil {
		if esClaveRepetida(err) {
			return nil, ErrCorreoRepetido
		}
		return nil, err
	}
	return &fila, nil
}

func (r *informeSemanalRepository) EliminarCorreo(id uint) error {
	res := r.db.Unscoped().Delete(&models.InformeSemanalCorreo{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *informeSemanalRepository) rechazarRepetido(correo string, excepto uint) error {
	var n int64
	q := r.db.Model(&models.InformeSemanalCorreo{}).Where("LOWER(correo) = ?", correo)
	if excepto > 0 {
		q = q.Where("id <> ?", excepto)
	}
	if err := q.Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return ErrCorreoRepetido
	}
	return nil
}

// ReservarEnvio deja la semana tomada para que no salga dos veces.
// false significa que esa semana ya se envió.
func (r *informeSemanalRepository) ReservarEnvio(semanaLunes string) (bool, error) {
	fila := models.InformeSemanalEnvio{SemanaLunes: semanaLunes}
	if err := r.db.Create(&fila).Error; err != nil {
		if esClaveRepetida(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *informeSemanalRepository) CerrarEnvio(semanaLunes string, destinatarios int) error {
	return r.db.Model(&models.InformeSemanalEnvio{}).
		Where("semana_lunes = ?", semanaLunes).
		Update("destinatarios", destinatarios).Error
}

func (r *informeSemanalRepository) SoltarEnvio(semanaLunes string) error {
	return r.db.Unscoped().Where("semana_lunes = ?", semanaLunes).Delete(&models.InformeSemanalEnvio{}).Error
}

func (r *informeSemanalRepository) UltimoEnvio() (*models.InformeSemanalEnvio, error) {
	var fila models.InformeSemanalEnvio
	err := r.db.Where("destinatarios > 0").Order("created_at desc").First(&fila).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &fila, nil
}

func esClaveRepetida(err error) bool {
	if err == nil {
		return false
	}
	texto := strings.ToLower(err.Error())
	return strings.Contains(texto, "duplicate") || strings.Contains(texto, "unique")
}
