package monthlyrecap

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/google/uuid"
)

const monthlyRecapScript = `
import asyncio, sys
from uuid import UUID
async def main():
    from core.database import get_session_factory
    from services.profile.build_monthly_recap import BuildMonthlyRecapService
    from api.profile.schemas import build_monthly_recap_response
    user_id = UUID(sys.argv[1])
    year = int(sys.argv[2])
    month = int(sys.argv[3])
    factory = get_session_factory()
    async with factory() as session:
        try:
            recap = await BuildMonthlyRecapService.build(session).execute(user_id, year=year, month=month)
        except BuildMonthlyRecapService.InvalidMonth:
            sys.exit(3)
        except BuildMonthlyRecapService.RecapNotFound:
            sys.exit(2)
        body = build_monthly_recap_response(recap).model_dump(mode='json')
        import orjson
        sys.stdout.buffer.write(orjson.dumps(body))
asyncio.run(main())
`

func pythonEnabled() bool {
	return os.Getenv("DIGEST_RECAP_PYTHON") != "0"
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

func runMonthlyRecapPython(ctx context.Context, userID uuid.UUID, year, month int) ([]byte, error) {
	if !pythonEnabled() {
		return nil, ErrNotFound
	}
	root := repoRootFromWD()
	if root == "" {
		return nil, ErrNotFound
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
		"python", "-c", monthlyRecapScript,
		userID.String(), fmt.Sprintf("%d", year), fmt.Sprintf("%d", month),
	)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			switch exit.ExitCode() {
			case 2:
				return nil, ErrNotFound
			case 3:
				return nil, ErrInvalidMonth
			}
		}
		if len(out) > 0 {
			return nil, fmt.Errorf("python monthly recap: %w: %s", err, out)
		}
		return nil, ErrNotFound
	}
	return out, nil
}