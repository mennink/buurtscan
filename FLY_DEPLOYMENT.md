# Fly.io Deployment Guide

## Quick Start

### 1. Install Fly CLI
```bash
brew install flyctl
flyctl auth login
```

### 2. Launch Your App
```bash
flyctl launch --name buurtscan --region ams
```

This will:
- Create a Fly app
- Generate `fly.toml`
- Optionally set up a PostgreSQL database

### 3. Deploy
```bash
flyctl deploy
```

---

## Database Setup

### Option A: Use Fly Postgres (Recommended)
```bash
# Create a PostgreSQL database on Fly.io
flyctl postgres create --name buurtscan-db

# Attach to app
flyctl postgres attach buurtscan-db --app buurtscan

# This automatically sets DATABASE_URL secret
```

### Option B: Use Supabase (External)
```bash
# Get connection string from Supabase
flyctl secrets set DATABASE_URL="postgres://user:password@host:5432/db"
```

---

## Environment Variables

```bash
# Set secrets (sensitive data)
flyctl secrets set DATABASE_URL="..."
flyctl secrets set PDOK_API_KEY="..."
flyctl secrets set CBS_API_KEY="..."
flyctl secrets set RVO_API_KEY="..."

# View secrets
flyctl secrets list

# Unset a secret
flyctl secrets unset VARIABLE_NAME
```

---

## Monitoring & Logs

```bash
# View live logs
flyctl logs

# View status
flyctl status

# View metrics
flyctl metrics

# SSH into machine (for debugging)
flyctl ssh console
```

---

## Scaling

```bash
# Scale to 2 instances
flyctl scale count 2

# Scale down to 1
flyctl scale count 1

# View current scaling
flyctl scale show
```

---

## Custom Domain

```bash
# Add a custom domain
flyctl certs create yourdomain.com

# View DNS records
flyctl certs show yourdomain.com
```

---

## Redeploy

```bash
# After code changes
git push
flyctl deploy

# Or directly from local repo
flyctl deploy --local-only
```

---

## Troubleshooting

```bash
# Check app status
flyctl status

# View recent deployment
flyctl releases

# Rollback to previous version
flyctl releases rollback

# Restart app
flyctl restart
```

---

## Cost Estimation

**Free Tier Includes:**
- 3 shared-CPU VMs (256MB RAM each)
- 3GB persistent storage
- 160GB outbound data/month
- Free HTTPS + Let's Encrypt

**Typical BuurtScan Cost:**
- **Free** with light usage
- ~$5-10/month if scaling beyond free tier

See [Fly.io Pricing](https://fly.io/docs/about/pricing/) for details.

---

## Next Steps

1. Set environment variables for your APIs
2. Deploy initial version
3. Monitor logs and metrics
4. Scale if needed
5. Set up monitoring/alerts

For more help: `flyctl help` or [Fly.io Docs](https://fly.io/docs/)
