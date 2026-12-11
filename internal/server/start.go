package server

func Start() error {
	clientManager := NewClientManager()
	portManager := NewPortManager(9000, 9999)
	return InitializeServer(clientManager, portManager)
}
