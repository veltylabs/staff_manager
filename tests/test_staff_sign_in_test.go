package tests

import (
	"testing"

	"github.com/veltylabs/staff_manager"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
)

// fakeAccounts es el doble de Deps.Accounts: la cuenta de cada RUT es "user-" + RUT; suspended dice qué cuentas
// están suspendidas.
type fakeAccounts struct {
	given     []string
	suspended map[string]bool
}

func (f *fakeAccounts) GiveSignIn(rut, name string) (string, error) {
	f.given = append(f.given, rut)
	return "user-" + rut, nil
}

func (f *fakeAccounts) SuspendSignIn(userID string) error {
	if f.suspended == nil {
		f.suspended = map[string]bool{}
	}
	f.suspended[userID] = true
	return nil
}

func (f *fakeAccounts) ResumeSignIn(userID string) error {
	delete(f.suspended, userID)
	return nil
}

// Un profesional guardado en «Personal» queda con SU cuenta de entrada (la de su RUT), no con la de quien lo creó:
// antes heredaba la del administrador y nunca podía entrar (P11, H-ACCESS-03).
func TestStaffSignIn_NewProfessionalGetsOwnAccount(t *testing.T) {
	accounts := &fakeAccounts{}
	devices := &fakeDevices{byIP: map[string]string{}}
	m, err := staffmanager.New(orm.New(mem.New()), staffmanager.Deps{
		IDs: &mockIDGen{}, Publisher: &mockPublisher{}, TenantID: testTenant, ValidateRUT: identityValidateRUT,
		Devices: devices, Registrar: devices, Accounts: accounts,
	})
	if err != nil {
		t.Fatal(err)
	}
	caller := crud.LoopbackActingAs(nil, "admin-user", m)
	caller.Call(router.Operation{Module: staffmanager.ModelName, Entity: "staff_member", Action: model.Create}, &crud.CreateArgs{
		Records: []model.Model{&staffmanager.StaffMember{Id: "s1", Rut: "12345678-5", Name: "Dra. Ana Rojas", IsActive: true}},
	}, nil, func(err error) {
		if err != nil {
			t.Fatalf("create: %v", err)
		}
	})
	got, err := m.GetStaff(testTenant, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if got.UserId != "user-12345678-5" {
		t.Fatalf("UserId = %q, want the professional's own account user-12345678-5 (never the creator's)", got.UserId)
	}
}

// Quitar «Activo» a un profesional suspende su cuenta de entrada (cierra sus sesiones y no lo deja entrar);
// devolvérselo la reactiva (SECURITY A2, H-ACCESS-04).
func TestStaffSignIn_InactiveSuspendsAccount(t *testing.T) {
	accounts := &fakeAccounts{}
	devices := &fakeDevices{byIP: map[string]string{}}
	m, err := staffmanager.New(orm.New(mem.New()), staffmanager.Deps{
		IDs: &mockIDGen{}, Publisher: &mockPublisher{}, TenantID: testTenant, ValidateRUT: identityValidateRUT,
		Devices: devices, Registrar: devices, Accounts: accounts,
	})
	if err != nil {
		t.Fatal(err)
	}
	caller := crud.LoopbackActingAs(nil, "admin-user", m)
	call := func(action model.Action, args model.Encodable) {
		t.Helper()
		caller.Call(router.Operation{Module: staffmanager.ModelName, Entity: "staff_member", Action: action}, args, nil, func(err error) {
			if err != nil {
				t.Fatalf("%v: %v", action, err)
			}
		})
	}
	call(model.Create, &crud.CreateArgs{Records: []model.Model{&staffmanager.StaffMember{Id: "s1", Rut: "12345678-5", Name: "Dra. Ana Rojas", IsActive: true}}})
	const account = "user-12345678-5"

	call(model.Update, &crud.UpdateArgs{IDs: []string{"s1"}, Fields: []string{staffmanager.StaffMember_.IsActive}, Record: &staffmanager.StaffMember{IsActive: false}})
	if !accounts.suspended[account] {
		t.Fatalf("unticking «Activo» must suspend %s", account)
	}
	call(model.Update, &crud.UpdateArgs{IDs: []string{"s1"}, Fields: []string{staffmanager.StaffMember_.IsActive}, Record: &staffmanager.StaffMember{IsActive: true}})
	if accounts.suspended[account] {
		t.Fatalf("ticking «Activo» again must let %s sign in", account)
	}
}
