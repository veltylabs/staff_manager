package staffmanager

type DeviceReader interface {
	FindByIP(ip string) (string, bool)
}

// DeviceRegistrar registra un computador con su IP y devuelve su id: lo usa el alta
// del primer administrador (RegisterFirstAdmin). device_manager lo implementa.
//
// Ejemplo: id, err := registrar.RegisterComputer("Ana (admin)", "192.168.1.50")
type DeviceRegistrar interface {
	RegisterComputer(name, ip string) (deviceID string, err error)
}

// SignInAccounts da a un profesional la cuenta con que entra con su RUT: la crea, o devuelve la que ya tiene ese RUT.
// Al quitarle «Activo», SuspendSignIn cierra sus sesiones abiertas y no lo deja volver a entrar; ResumeSignIn lo
// deja entrar de nuevo. La app la entrega armada desde su modo de entrada (appkit: Deps.SignInAccounts); el módulo no
// importa auth.
//
// Ejemplo: userID, err := accounts.GiveSignIn("8.123.456-6", "Dra. Ana Rojas")
type SignInAccounts interface {
	GiveSignIn(rut, name string) (userID string, err error)
	SuspendSignIn(userID string) error
	ResumeSignIn(userID string) error
}

// DeviceAssignments responde si un ocupante usa un equipo por sus turnos: el PC del box donde trabaja (room_layout,
// mapa de ocupación). Con él, el PC habilitado de cada profesional sale de su asignación y no de una lista aparte.
// La app lo conecta; el módulo no importa room_layout.
//
// Ejemplo: ok, err := assignments.UsesDevice(tenantID, staffID, deviceID)
type DeviceAssignments interface {
	UsesDevice(tenantID, occupantID, deviceID string) (bool, error)
}
