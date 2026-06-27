# 🚀 BuurtScan Development Guide

## Project Setup

Your BuurtScan project has been fully scaffolded! Here's what's been created:

### 📁 Project Structure

```
buurtscan/
├── backend/                 # Go application
│   ├── cmd/server/         # Entry point
│   ├── internal/
│   │   ├── api/            # HTTP handlers & middleware
│   │   ├── data/           # Database layer
│   │   ├── models/         # Data structures
│   │   ├── services/       # External API clients
│   │   └── config/         # Configuration management
│   ├── go.mod / go.sum     # Go dependencies
│   └── migrations/         # Database migrations
├── frontend/
│   ├── templates/          # HTML/HTMX templates
│   └── static/             # CSS, JS, assets
├── db/
│   ├── schema.sql          # Full database schema
│   └── migrations/         # Migration files
├── Dockerfile              # Container definition
├── docker-compose.yml      # Local dev environment
├── fly.toml               # Fly.io deployment config
├── Makefile               # Development tasks
└── .env.example           # Environment template
```

---

## 🛠️ Getting Started

### 1. **Install Prerequisites**
```bash
# macOS with Homebrew
brew install go postgresql docker

# Verify installations
go version
docker --version
```

### 2. **Configure Environment**
```bash
cp .env.example .env
# Edit .env and add your API keys (optional for initial development)
```

### 3. **Start Development Environment**
```bash
# Using Docker Compose (recommended)
make dev

# Or manually
docker-compose up -d

# View logs
make dev-logs
```

### 4. **Access the Application**
- **App**: http://localhost:8080
- **Database**: localhost:5432 (buurtscan:buurtscan)

---

## 📝 Available Commands

```bash
make help          # Show all available commands
make dev           # Start dev environment with docker-compose
make build         # Build Docker image
make run           # Run with docker-compose
make test          # Run Go tests
make clean         # Stop containers & clean
make migrate       # Run database migrations
make logs          # View Fly.io logs
make db-shell      # Access PostgreSQL shell
make app-shell     # Access app container shell
```

---

## 🔧 Development Workflow

### Backend Development (Go)

**Option 1: With Docker Compose**
```bash
make dev
make dev-logs    # Watch logs
```

**Option 2: Local Go Development**
```bash
cd backend
go mod download
go run ./cmd/server
```

**Option 3: With Live Reload (Air)**
```bash
cd backend
go install github.com/cosmtrek/air@latest
air  # Watches for changes and reloads
```

### Frontend Development

Modify HTML templates in `frontend/templates/`:
- `layout.html` - Base template
- `search.html` - Address search component
- `neighborhood.html` - Neighborhood stats display
- `address.html` - Individual address view

HTMX handles dynamic interactions without page reloads. CSS is in `frontend/static/css/main.css`.

### Database Management

```bash
# Connect to database
make db-shell

# Run migrations
make migrate

# View schema
psql $(DATABASE_URL) -c "\dt"
```

---

## 🗄️ Database Setup

The PostgreSQL schema includes:

- **addresses** - Dutch addresses from BAG registry
- **neighborhoods** - Area statistics (CBS data)
- **energy_labels** - Building energy performance (RVO)
- **amenities** - Points of interest
- **eco_factors** - Environmental metrics

PostGIS is enabled for geospatial queries.

---

## 🔌 External Data Sources

### PDOK (Address Autocomplete)
- **API**: https://api.pdok.nl/bzk/locatieserver/search/free
- **Handler**: `backend/internal/services/pdok_service.go`
- **No authentication required for free tier**

### CBS (Neighborhood Statistics)
- **API**: https://odata.cbs.nl
- **Handler**: `backend/internal/services/cbs_service.go`
- **Integration pending** - Requires CBS account

### RVO (Energy Labels)
- **Data**: https://rvo.nl (Dutch energy labels)
- **Handler**: `backend/internal/services/rvo_service.go`
- **Integration pending** - Requires API credentials

---

## 📦 Deployment with Fly.io

### Prerequisites
```bash
# Install Fly CLI
brew install flyctl

# Login to Fly.io
flyctl auth login
```

### Initial Deployment
```bash
# Set up Fly app and PostgreSQL database
flyctl launch --name buurtscan

# Deploy
make deploy

# View logs
make logs
```

### Environment Variables on Fly.io
```bash
flyctl secrets set DATABASE_URL="postgres://..."
flyctl secrets set PDOK_API_KEY="your-key"
flyctl secrets set CBS_API_KEY="your-key"
flyctl secrets set RVO_API_KEY="your-key"
```

### Scaling & Monitoring
```bash
# Scale machines
flyctl scale count 2

# View app status
flyctl status

# View metrics
flyctl metrics
```

---

## 🧪 Testing

```bash
cd backend
go test ./...                    # Run all tests
go test -v ./...               # Verbose output
go test -cover ./...           # With coverage
go test -run TestHandler ./... # Run specific test
```

---

## 🐛 Troubleshooting

### Docker Issues
```bash
# Clear containers and rebuild
make clean
docker-compose build --no-cache

# Check logs
docker-compose logs postgres
docker-compose logs app
```

### Database Connection Issues
```bash
# Verify database is running
docker ps | grep postgres

# Test connection
psql postgres://buurtscan:buurtscan@localhost:5432/buurtscan

# Restart database
docker-compose restart postgres
```

### Go Module Issues
```bash
cd backend
go clean -cache
go mod tidy
go mod download
```

---

## 📚 Next Steps

1. **Implement PDOK Integration**
   - Test address search with real BAG API
   - Add address autocomplete results

2. **Integrate CBS Data**
   - Get API credentials from CBS
   - Implement neighborhood statistics fetching

3. **Add Energy Label Data**
   - Get RVO data access
   - Create energy label lookup

4. **Build Frontend UI**
   - Complete HTMX templates
   - Add Tailwind CSS styling
   - Test with sample data

5. **Add Testing**
   - Unit tests for handlers
   - Integration tests with database
   - End-to-end tests

6. **Deploy to Production**
   - Set environment variables on Fly.io
   - Configure custom domain
   - Set up monitoring/alerts

---

## 📖 Useful Resources

- [Go Documentation](https://golang.org/doc/)
- [HTMX Documentation](https://htmx.org/)
- [Tailwind CSS](https://tailwindcss.com/)
- [DaisyUI Components](https://daisyui.com/)
- [PostgreSQL PostGIS](https://postgis.net/)
- [Fly.io Docs](https://fly.io/docs/)
- [PDOK Services](https://pdok.nl/)
- [CBS Open Data](https://www.cbs.nl/en-gb/general/our-tasks/data-services/open-data)

---

## 💡 Tips

- Use `make dev` for a complete development environment
- Check `Makefile` for all available commands
- Modify `.env` for local development variables
- Keep `fly.toml` in sync with your Dockerfile
- Always test database migrations before deploying

---

**Happy coding! 🎉**
