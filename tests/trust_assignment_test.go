package tests

import (
	"testing"

	staffmanager "github.com/veltylabs/staff_manager"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
)

// fakeAssignments es el doble de Deps.Assignments: qué equipo usa cada ocupante por sus turnos (room_layout).
type fakeAssignments struct{ uses map[string]string } // occupantID → deviceID

func (f *fakeAssignments) UsesDevice(tenantID, occupantID, deviceID string) (bool, error) {
	return f.uses[occupantID] == deviceID, nil
}

// Un profesional entra desde el PC del box donde tiene turno, sin fila staff_device: el PC habilitado sale de su
// asignación en el mapa de ocupación (D5). Desde otro PC, no.
func TestTrust_DeviceFromAssignment(t *testing.T) {
	devices := &fakeDevices{byIP: map[string]string{"192.168.1.22": "pc-box2", "192.168.1.23": "pc-box3"}}
	assignments := &fakeAssignments{uses: map[string]string{}}
	m, err := staffmanager.New(orm.New(mem.New()), staffmanager.Deps{
		IDs: &mockIDGen{}, Publisher: &mockPublisher{}, TenantID: testTenant, ValidateRUT: identityValidateRUT,
		Devices: devices, Registrar: devices, Assignments: assignments,
	})
	if err != nil {
		t.Fatal(err)
	}
	ana := importStaff(t, m, staffmanager.StaffMember{UserId: "user-ana", Rut: "12345678-5", Name: "Dra. Ana Rojas", IsActive: true})
	assignments.uses[ana.Id] = "pc-box2"

	if !m.IsTrustedIP("user-ana", "192.168.1.22") {
		t.Error("the PC of the room she works in must let her in")
	}
	if m.IsTrustedIP("user-ana", "192.168.1.23") {
		t.Error("a PC of a room she does not work in must not let her in")
	}
}
