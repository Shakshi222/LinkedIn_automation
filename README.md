Educational Purpose Only

This project is a technical proof-of-concept created solely for educational and evaluation purposes. It demonstrates browser automation patterns, human-like behavior simulation, and anti-detection techniques in a controlled environment.

Terms of Service Violation

Automating LinkedIn directly violates LinkedIn’s Terms of Service.
Using automation tools on real LinkedIn accounts may lead to:

Permanent account bans

Legal action

Account restrictions or data loss

Do Not Use in Production

This tool must not be used on live LinkedIn accounts or deployed in production environments.
It exists only to demonstrate automation engineering skills.

📌 Project Overview

This repository contains a Go-based LinkedIn automation proof-of-concept built using the Rod browser automation library.

The goal of this assignment is to demonstrate:

Advanced browser automation techniques

Human-like behavior simulation

Anti-bot and stealth mechanisms

Clean, modular Go architecture

The project focuses on quality, stealth, and correctness, not production usage.

🎯 Objectives

Showcase sophisticated browser automation in Go

Implement realistic human behavior patterns

Apply multiple stealth and anti-detection techniques

Maintain clean, maintainable, and extensible code architecture

🧠 Core Features
🔐 Authentication System

Login using credentials from environment variables

Graceful handling of login failures

Detection of security checkpoints (2FA, captcha)

Session persistence using cookies

🔍 Search & Targeting

Search users by:

Job title

Company

Location

Keywords

Efficient profile URL extraction

Pagination handling

Duplicate profile detection

🤝 Connection Requests

Navigate to profiles programmatically

Precisely locate and click Connect

Send personalized notes (within character limits)

Daily request limits and tracking

💬 Messaging System

Detect newly accepted connections

Automated follow-up messaging

Template-based messages with dynamic variables

Message history tracking

🕵️ Anti-Bot & Stealth Techniques

This project implements 8+ anti-detection mechanisms, including all mandatory requirements.

✅ Mandatory Techniques

Human-like Mouse Movement

Bézier curves

Variable speed

Natural overshoot and micro-corrections

Randomized Timing Patterns

Random delays between actions

Variable think-time and scroll timing

Human-like interaction pacing

Browser Fingerprint Masking

Custom user agents

Randomized viewport sizes

Disabled navigator.webdriver

Masked automation indicators

➕ Additional Techniques

Random scrolling behavior with acceleration/deceleration

Realistic typing simulation (typos + corrections)

Mouse hovering and idle movements

Activity scheduling (business hours + breaks)

Rate limiting and cooldown enforcement

🧱 Architecture Overview
linkedin-automation-poc/
│
├── cmd/
│   └── main.go              # Application entry point
│
├── internal/
│   ├── auth/                # Authentication & session handling
│   ├── search/              # Search and profile discovery
│   ├── message/             # Messaging logic
│   ├── connect/             # Connection request handling
│   ├── stealth/             # Anti-detection & human behavior
│   ├── storage/             # State persistence
│   ├── config/              # Configuration management
│   └── logger/              # Structured logging
│
├── config.yaml              # Application configuration
├── .env.example             # Environment variable template
├── go.mod / go.sum          # Go module files
└── README.md

⚙️ Configuration
Environment Variables (.env.example)
LINKEDIN_EMAIL=your_email_here
LINKEDIN_PASSWORD=your_password_here
HEADLESS=false
LOG_LEVEL=info


⚠️ Never commit real credentials

Config File (config.yaml)

Timeouts

Rate limits

Daily quotas

Stealth behavior tuning

Scheduling windows

All values support environment variable overrides.

🗂️ State Persistence

Tracks:

Sent connection requests

Accepted connections

Sent messages

Supports resuming execution after interruptions

Uses JSON / SQLite-based storage

📊 Logging

Structured, leveled logging:

debug

info

warn

error

Timestamped entries

Context-aware logs for easier debugging

🧪 How to Run (Demo Only)
go mod tidy
go run cmd/main.go


⚠️ Run only in controlled test environments.

Logging & state tracking

📎 Video link provided in submission form
