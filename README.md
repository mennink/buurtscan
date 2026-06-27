# 🏡 BuurtScan 

A blazingly fast, lightweight web application that maps the sustainability, liveability, and key statistics of any Dutch neighborhood. Powered by **Go**, **HTMX**, and official **Dutch Open Data**.

No heavy JavaScript frameworks, no tracking, just server-rendered speed.

---

## ✨ Features

- **Instant Address Autocomplete:** Live suggestions as you type, fetched directly from the official BAG API.
- **Home Insights:** View building year, surface area, and official energy labels (RVO data).
- **Neighborhood Analytics:** Real-time metrics on neighborhood demographics, income levels, and nearby amenities (CBS data).
- **Eco & Climate Metrics:** Quick assessment of local green spaces and environmental factors.
- **Blazing Fast UX:** A modern Single-Page Application (SPA) experience using HTMX—no full page reloads.

## 🛠️ Tech Stack

- **Backend:** Go (Golang) — clean, standard library-focused, and highly concurrent.
- **Frontend:** HTMX + Tailwind CSS (via DaisyUI components) — interactive UI with zero complex JS build steps.
- **Database:** PostgreSQL (with PostGIS for geospatial queries, hosted on Supabase).
- **Hosting:** Deployable on free tiers like Render, Fly.io, or Koyeb due to Go's minimal memory footprint.

## 📊 Open Data Sources Used

This project relies entirely on public and open datasets provided by the Dutch government:
- **[PDOK / BAG API](https://pdok.nl):** Basisregistratie Adressen en Gebouwen (Addresses & Buildings).
- **[CBS Open Data](https://cbs.nl):** Centraal Bureau voor de Statistiek (Neighborhood statistics).
- **[RVO](https://rvo.nl):** Energielabels (Energy performance data).

---

## 🚀 Getting Started (Local Development)

### Prerequisites
- Go 1.21 or higher
- A free Supabase (PostgreSQL) database instance

### Installation

1. **Clone the repository:**
   ```bash
   git clone https://github.com
   cd YOUR_REPO_NAME
   ```

2. **Set up your environment variables:**
   Create a `.env` file in the root directory:
   ```env
   DATABASE_URL=postgres://user:password@localhost:5432/dbname
   PORT=8080
   ```

3. **Run the application:**
   ```bash
   go run main.go
   ```
   Open `http://localhost:8080` in your browser.

## 📄 License
This project is open-source and available under the [MIT License](LICENSE).
