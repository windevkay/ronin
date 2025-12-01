package ronin

import "github.com/windevkay/ronin/pkg"

// r - read, w - write, i - idle
type serverConfig struct {
	port, rTimeout, wTimeout, iTimeout int
}

func (sc serverConfig) init() {
	var err error

	port, err := pkg.ReadEnvInt("PORT")
	readTimeout, err := pkg.ReadEnvInt("SERVER_READ_TIMEOUT")
	writeTimeout, err := pkg.ReadEnvInt("SERVER_WRITE_TIMEOUT")
	idleTimeout, err := pkg.ReadEnvInt("SERVER_IDLE_TIMEOUT")

	if err != nil {
		panic("initializing server configuration failed")
	}

	sc.port, sc.rTimeout, sc.wTimeout, sc.iTimeout = port, readTimeout, writeTimeout, idleTimeout
}

type config struct {
	serverConfig
}

func setup() application {
	var serverConfig serverConfig
	serverConfig.init()

	app := application{
		cfg: config{
			serverConfig,
		},
	}
	return app
}
