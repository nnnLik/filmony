package support

import (
	"os"
)

func testDatabaseURL() string {
	return os.Getenv("DATABASE_TEST_URL")
}

func jwtSecret() string {
	if s := os.Getenv("AUTH_JWT_SECRET"); s != "" {
		return s
	}
	return "development-only-change-me-32chars!!"
}

func testSchema() string {
	if s := os.Getenv("PYTEST_DB_SCHEMA"); s != "" {
		return s
	}
	return "pytest_go_int"
}