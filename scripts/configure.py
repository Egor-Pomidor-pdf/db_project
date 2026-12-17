import secrets
from pathlib import Path

if __name__ == "__main__":
    template = Path(".env.example").read_text(encoding="utf8")
    with Path(".env").open("x", encoding="utf8") as file:
        for line in template.splitlines():
            if line.split("=")[0] in {
                "MIGRATION_PASS",
                "DB_PASS",
                "ADMIN_PASSWORD",
                "SECRET_KEY",
                "REFRESH_SECRET_KEY",
            }:
                line += secrets.token_urlsafe(32)
            print(line, file=file)
