package identity

import (
	"context"

	"nepali-panchanga-be/internal/platform/locale"
)

// CountryCode is a calling code offered beside a mobile number.
type CountryCode struct {
	DialCode string `json:"dial_code"`
	ISO      string `json:"iso" gorm:"column:iso"`
	Name     string `json:"name"`
}

// CountryCodes lists the codes, Nepal first, named in the reader's language.
func (identityService *Service) CountryCodes(ctx context.Context) ([]CountryCode, error) {
	codes := []CountryCode{}
	err := identityService.Database.WithContext(ctx).Raw("SELECT dial_code, iso, " +
		locale.Text(ctx, "name_en", "name_ne") + " AS name FROM country_codes ORDER BY position").Scan(&codes).Error
	return codes, err
}
