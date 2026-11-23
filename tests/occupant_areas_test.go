package tests

import (
	"testing"

	staffmanager "github.com/veltylabs/staff_manager"
)

// El mapa de ocupación filtra a los profesionales por área: OccupantAreas entrega la especialidad de cada uno activo;
// sin especialidad, o inactivo, no aparece.
func TestOccupantAreas_SpecialtyOfActiveStaff(t *testing.T) {
	m := setup(t, nil)
	ana := importStaff(t, m, staffmanager.StaffMember{UserId: "u-ana", Rut: "12345678-5", Name: "Ana", Specialty: "Traumatología", IsActive: true})
	importStaff(t, m, staffmanager.StaffMember{UserId: "u-beto", Rut: "11111111-1", Name: "Beto", IsActive: true})
	importStaff(t, m, staffmanager.StaffMember{UserId: "u-cami", Rut: "22222222-2", Name: "Cami", Specialty: "Pediatría", IsActive: false})
	areas, err := m.OccupantAreas(testTenant)
	if err != nil {
		t.Fatal(err)
	}
	if len(areas) != 1 || areas[0].Key != ana.Id || areas[0].Value != "Traumatología" {
		t.Fatalf("areas = %+v, want only Ana in Traumatología", areas)
	}
}
