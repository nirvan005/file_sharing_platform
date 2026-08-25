$env:PORT="8081"
$env:DATABASE_URL="postgres://aurora:aurora_secure_pass_123@localhost:5432/file_sharing?sslmode=disable"
$env:JWT_SECRET="super_secret_aurora_vault_key_2026"
$env:STORAGE_PATH="./data/storage"

go run ./cmd/server/main.go
