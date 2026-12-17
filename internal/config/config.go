package config

import platformconfig "github.com/vald3mare/rudstock-platform/config"

// Config собирается из переменных окружения на старте приложения.
// У всего, кроме секретов, есть значение по умолчанию; секреты обязательны,
// поэтому приложение падает, если они не заданы.
type Config struct {
	// HTTPAddr это адрес, на котором слушает HTTP-сервер, например ":8080".
	HTTPAddr string `env:"HTTP_ADDR" envDefault:":8081"`
	// DBDSN это строка подключения к Postgres. Содержит пароль,
	// поэтому значения по умолчанию у неё нет: локально берётся из .env.
	DBDSN string `env:"DB_DSN,required"`
	// LogLevel это уровень логирования: DEBUG, INFO, WARN, ERROR.
	LogLevel string `env:"LOG_LEVEL" envDefault:"INFO"`
	// EnvMode различает окружения: development, staging, production.
	EnvMode string `env:"ENV_MODE" envDefault:"development"`
	// CORSOrigins это адреса фронта, которым браузер разрешит читать ответы, через запятую.
	CORSOrigins []string `env:"CORS_ORIGINS" envSeparator:"," envDefault:"http://localhost:5173"`
	// AuthURL адрес rudstock-auth для проверки Bearer-токенов.
	AuthURL string `env:"AUTH_URL,notEmpty" envDefault:"http://localhost:8082"`
}

// Load читает .env (если он есть), затем конфигурацию из окружения
// и проверяет обязательные поля.
func Load() (*Config, error) {
	cfg := &Config{}
	if err := platformconfig.Load(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
