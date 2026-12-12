package personaldigest

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/google/uuid"
)

const weeklyDigestScript = `
import asyncio, sys
from uuid import UUID
async def main():
    from core.database import get_session_factory
    from services.personal_digest.build_personal_digest import BuildPersonalDigestService
    from api.profile.schemas import build_personal_digest_response
    user_id = UUID(sys.argv[1])
    period_key = sys.argv[2] if len(sys.argv) > 2 and sys.argv[2] != '' else None
    factory = get_session_factory()
    async with factory() as session:
        try:
            digest = await BuildPersonalDigestService.build(session).execute(
                user_id, period='week', period_key=period_key,
            )
        except ValueError:
            sys.exit(4)
        except BuildPersonalDigestService.DigestNotFound:
            sys.exit(2)
        body = build_personal_digest_response(digest).model_dump(mode='json')
        import orjson
        sys.stdout.buffer.write(orjson.dumps(body))
asyncio.run(main())
`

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

func pythonEnabled() bool {
	return os.Getenv("DIGEST_RECAP_PYTHON") != "0"
}

func runWeeklyDigestPython(ctx context.Context, userID uuid.UUID, periodKey string) ([]byte, error) {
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
		"python", "-c", weeklyDigestScript,
		userID.String(), periodKey,
	)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			switch exit.ExitCode() {
			case 2:
				return nil, ErrNotFound
			case 4:
				return nil, ErrInvalidPeriod
			}
		}
		if len(out) > 0 {
			return nil, fmt.Errorf("python weekly digest: %w: %s", err, out)
		}
		return nil, ErrNotFound
	}
	return out, nil
}