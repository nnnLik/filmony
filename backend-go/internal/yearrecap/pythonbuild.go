package yearrecap

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/google/uuid"
)

const pythonBuildScript = `
import asyncio, sys
from uuid import UUID
async def main():
    from core.database import get_session_factory
    from services.year_recap.get_or_build_year_recap import GetOrBuildYearRecapService
    from services.year_recap.build_year_recap import BuildYearRecapService
    user_id = UUID(sys.argv[1])
    year = int(sys.argv[2])
    factory = get_session_factory()
    async with factory() as session:
        try:
            await GetOrBuildYearRecapService.build(session).execute(user_id, year=year)
        except BuildYearRecapService.RecapNotFound:
            sys.exit(2)
asyncio.run(main())
`

// TryPythonBuild invokes the Python builder in the backend container (migration bridge).
func TryPythonBuild(ctx context.Context, repoRoot string, userID uuid.UUID, year int) error {
	if os.Getenv("YEAR_RECAP_PYTHON_BUILD") != "1" {
		return ErrNotFound
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_TEST_URL")
	}
	cmd := exec.CommandContext(ctx,
		"docker", "compose", "-f", "docker-compose.yml", "exec", "-T",
		"-e", "DATABASE_URL="+dbURL,
		"-w", "/opt/app",
		"backend",
		"python", "-c", pythonBuildScript,
		userID.String(), fmt.Sprintf("%d", year),
	)
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	if err != nil {
		if len(out) > 0 {
			return fmt.Errorf("python year recap build: %w: %s", err, out)
		}
		return ErrNotFound
	}
	return nil
}

func repoRootFromWD() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "docker-compose.yml")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}