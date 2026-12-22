# AdOps Pro - Enterprise Ad Server Management Dashboard (React.js + Vite)

A modern, production-ready React.js web application migrated from HTML templates into a clean, componentized React + TypeScript architecture. Built with **Vite, React Router v6, TailwindCSS, React Hook Form, Zod validation, and Axios**.

---

## Tech Stack

- **Framework**: [React 18](https://react.dev/) + [Vite](https://vitejs.dev/)
- **Language**: [TypeScript](https://www.typescriptlang.org/)
- **Routing**: [React Router v6](https://reactrouter.com/)
- **Styling**: [TailwindCSS](https://tailwindcss.com/)
- **Icons**: [Lucide React](https://lucide.dev/)
- **Forms & Validation**: [React Hook Form](https://react-hook-form.com/) + [Zod](https://zod.dev/)
- **HTTP Client**: [Axios](https://axios-http.com/)
- **State Management**: React Context (`AuthContext` & `NotificationContext`)

---

## Project Structure

```text
src/
├── assets/             # Static styles and resources
├── components/         # Reusable UI components
│   ├── common/         # Toast, Modal, StatCard, LoadingSpinner
│   └── layout/         # AppLayout, Sidebar, Header, AuthLayout
├── context/            # AuthContext, NotificationContext
├── data/               # Mock data generators for offline readiness
├── pages/              # 11 Page view components
├── routes/             # AppRoutes, ProtectedRoute
├── services/           # Centralized API layer (apiClient, authService, etc.)
├── types/              # TypeScript interface definitions
├── App.tsx             # Root application wrapper
├── main.tsx            # React DOM entry point
└── index.css           # Global Tailwind CSS imports
```

---

## Available Routes

| Path | View Component | Description | Access Level |
| :--- | :--- | :--- | :--- |
| `/` | `PortalHome` | Landing portal & operational module directory | Public |
| `/login` | `Login` | Corporate sign-in form with validation | Public (Guest) |
| `/signup` | `Signup` | Enterprise registration form with validation | Public (Guest) |
| `/dashboard` | `Dashboard` | Advertiser KPIs, campaign performance table, alerts | Protected |
| `/enterprise` | `Enterprise` | Real-time RTB auction stream log & QPS telemetry | Protected |
| `/campaign-creator`| `CampaignCreator`| Multi-step wizard & budget reach estimator | Protected |
| `/creative-library`| `CreativeLibrary`| Format category tabs & upload asset dropzone modal | Protected |
| `/performance-lab` | `PerformanceLab` | AI creative scoring & predicted CTR generator | Protected |
| `/audience-builder`| `AudienceBuilder`| Interest tag builder & live reach calculator | Protected |
| `/billing` | `Billing` | Balance bento cards & instant wallet top-up modal | Protected |
| `/settings` | `Settings` | Organization profile, team invites & API key generator| Protected |
| `*` | `NotFound` | 404 Not Found fallback view | Public |

---

## Getting Started

### Prerequisites

- [Node.js](https://nodejs.org/) v18.0 or higher
- npm v9.0 or higher

### Installation

```bash
# Install dependencies
npm install

# Start local Vite development server
npm run dev
```

The application will launch automatically at `http://localhost:3000`.

### Production Build & Linting

```bash
# Run TypeScript compilation and Vite production build
npm run build

# Run ESLint validation
npm run lint

# Preview production build locally
npm run preview
```

---

## Environment Variables

Copy `.env.example` to `.env`:

```env
VITE_API_BASE_URL=http://localhost:8000/api
VITE_ENABLE_MOCK_SERVICES=true
```

---

## Authentication & Services Architecture

- **`AuthContext`**: Manages user session state and JWT tokens in `localStorage`. Automatically handles session restoration on refresh.
- **Service Abstraction (`src/services/`)**: Centralized API clients using `Axios` with request/response interceptors. All services include mock data fallbacks so the application operates seamlessly out-of-the-box without an active backend server.

---

## Deployment Compatibility

### SPA Routing Rule (Nginx)

When deploying the production build (`dist/`) to Nginx, add the fallback rule to handle client-side routing:

```nginx
server {
    listen 80;
    server_name yourdomain.com;

    location / {
        root /usr/share/nginx/html;
        index index.html;
        try_files $uri $uri/ /index.html;
    }
}
```

### Vercel / Netlify / Docker
- **Vercel / Netlify**: Automatic Vite detection with `npm run build` build command and `dist` output directory.
- **Docker**: Multistage build using `node:18-alpine` for building and `nginx:alpine` for hosting.
