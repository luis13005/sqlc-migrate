createmigration:
	migrate create -ext=sql/migrations -seq init

migrate:
	wsl migrate -path=sql/migrations -database "postgresql://admin:admin@localhost:5432/faculdade?sslmode=disable" -verbose up

migratedown:
	wsl migrate -path=sql/migrations -database "postgresql://admin:admin@localhost:5432/faculdade?sslmode=disable" -verbose down


.PHONY: createmigration migrate migratedown