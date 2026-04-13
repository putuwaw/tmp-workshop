# Frontend - CSV File Processor (Rails)
This is the Ruby on Rails-based frontend for the CSV File Processor project. It provides a user interface for
authentication, CSV data uploading, and data visualization by communicating with the Go backend.

## Features Implemented
- **Authentication:** Session-based login that proxies to the Go backend's JWT system.
- **CSV Upload:** User-friendly interface to upload CSV files, which are streamed to the Go backend for processing.
- **Transaction List:** Real-time view of processed transactions fetched from the backend.
- **Data Visualization:** Interactive dashboard using `Chartkick` and `Google Charts` showing:
    - Overall summary (Total Transactions & Revenue).
    - Transaction Volume Trends (Area Chart).
    - Revenue Distribution by Category (Donut Chart).
    - Market Share by Operator (Pie Chart).
    - Daily Revenue Growth (Line Chart).
- **Responsive UI:** Modern, clean interface built with **Vanilla CSS** and optimized for various screen sizes.

## UI & Design System
- **Style Guide:** All frontend development must strictly adhere to the design system, colors, typography, and layout patterns defined in `docs/fazz_homepage.html`. This file serves as the primary reference for the "Fazz" brand aesthetic.

## Architecture
- `app/app/services/`: `BackendService` - Encapsulates all API logic using `httparty`.
- `app/app/controllers/`:
    - `SessionsController`: Handles login/logout and Rails session management.
    - `DashboardController`: Manages the main interface, file uploads, and data preparation for charts.
- `app/app/views/`:
    - `sessions/`: Login interface.
    - `dashboard/`: Main dashboard and visualization views.
- `app/app/assets/stylesheets/`: Custom Vanilla CSS theme.

## Tech Stack
- **Framework:** Ruby on Rails 8.1.3
- **API Client:** HTTParty
- **Visualization:** Chartkick & Groupdate
- **Styling:** Vanilla CSS (No Tailwind/Bootstrap)
- **Asset Pipeline:** Propshaft

## Getting Started
### Configuration
An `.env` file in the `app/` directory (created during setup) with the following variable:
```bash
BACKEND_URL=http://localhost:8080
```
### Running Locally
From the `app/` directory:
1. Install dependencies:
   ```bash
   bundle install
   ```
2. Start the Rails server (on port 3000 to avoid conflict with backend):
   ```bash
   bin/rails server -p 3000
   ```
3. Open `http://localhost:3000` in your browser.

## Web Routes
- `GET /login`: User login page.
- `POST /login`: Authentication action.
- `DELETE /logout`: Clear local session.
- `GET /`: Dashboard index (List transactions & Upload form).
- `POST /dashboard/upload`: Action for CSV file upload.
- `GET /dashboard/visualization`: Aggregated data charts.
