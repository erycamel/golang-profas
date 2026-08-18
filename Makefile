## RUN APPLICATION
run:
	@echo -e "🚀 Running the application..."
	@go run *.go

## RUN TESTS
test:
	@echo -e "🔍 Running tests..."
	@go test -v ./tests/*

## INSTALL SWAG CLI TOOL & PACKAGES
install_swag:
	@echo -e "📥 Installing Swag CLI and dependencies..."
	@which swag >/dev/null 2>&1 || (echo -e "❌ Swag CLI not found! Installing now..." && go install github.com/swaggo/swag/cmd/swag@latest)
	@echo -e "🔄 Updating project dependencies for Swag..."
	@go mod tidy
	@go mod download
	@echo -e "✅ Swag installation complete!"

## GENERATE API DOCUMENTATION
generate_docs: install_swag
	@echo -e "📜 Generating API documentation using Swag..."
	@swag init
	@echo -e "✅ API documentation generated successfully!"

## GENERATE API DOCUMENTATION
install_packages:
	@echo -e "📥 Installing required packages..."
	@go get -u github.com/spf13/cobra
	@go get -u gorm.io/driver/mysql
	@go get -u gorm.io/gorm
	@go get -u github.com/gin-gonic/gin
	@go get -u github.com/golang-jwt/jwt/v5
	@go get -u github.com/google/uuid
# 	@go get -u github.com/gin-gonic/gin/binding
# 	@go get -u github.com/gin-contrib/gzip
# 	@go get -u github.com/go-playground/validator/v10
# 	@go get -u github.com/go-redis/redis/v7
# 	@go get -u github.com/go-sql-driver/mysql
# 	@go get -u github.com/jmoiron/sqlx
# 	@go get -u golang.org/x/crypto/bcrypt
# 	@go get -u github.com/swaggo/swag
# 	@go get -u github.com/johnfercher/maroto/v2
# 	@go get -u github.com/johnfercher/maroto/v2/pkg/components/col
# 	@go get -u github.com/joho/godotenv
# 	@go get -u github.com/swaggo/files
# 	@go get -u github.com/swaggo/gin-swagger
	@go mod tidy
	@go mod download
	@echo -e "✅ Package installation complete!"
