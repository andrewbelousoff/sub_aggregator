package config
import "os"
type Config struct {
	ServerPort string
	DBDSN      string
}
func LoadConfig() (*Config, error) {
	port := os.Getenv("SERVER_PORT")
	if port == "" { port = "8080" }
	dsn := "host=" + os.Getenv("DB_HOST") + " port=" + os.Getenv("DB_PORT") + " user=" + os.Getenv("DB_USER") + " password=" + os.Getenv("DB_PASSWORD") + " dbname=" + os.Getenv("DB_NAME") + " sslmode=" + os.Getenv("DB_SSLMODE")
	return &Config{ServerPort: port, DBDSN: dsn}, nil
}
