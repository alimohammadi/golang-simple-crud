build:
	@go build -o bin/wingo-streaming

run: build
	@./bin/wingo-streaming

test:
	@go test -v ./...

users_table_up:
	@migrate -path migrations -database "postgres://postgres:mysecretpassword@localhost:5432/postgres?sslmode=disable" up

create_users_table:
	@docker exec -i postgres psql -U postgres -d postgres -c "\
	CREATE TABLE IF NOT EXISTS users ( \
	    id bigserial PRIMARY KEY, \
	    createdAt timestamp(0) with time zone NOT NULL DEFAULT NOW(), \
	    username text NOT NULL, \
	    phoneNumber text UNIQUE, \
	    email text UNIQUE, \
	    password text NOT NULL, \
	    assignedGames jsonb DEFAULT '[]'::jsonb \
	);"
	
show_users_table:
	@docker exec -i postgres psql -U postgres -d postgres -c "SELECT * FROM users;"

clear_users_table:
	@docker exec -i postgres psql -U postgres -d postgres -c "DROP TABLE IF EXISTS users;"
