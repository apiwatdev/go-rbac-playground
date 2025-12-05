# Frontend – go-rbac-playground

This is the **Next.js frontend** for the `go-rbac-playground` project.  
It focuses on:

- Providing a simple UI for **Google Login**
- Exchanging the Google ID Token for the backend **application JWT**
- Demonstrating how to call protected backend APIs using the JWT

The frontend is intentionally simple and is meant for practice and experimentation.

## Tech Stack

- Next.js 13+ (App Router)
- React
- Google Identity Services (JavaScript client)

## Suggested Directory Layout

```text
frontend/
├── app/
│   ├── login/
│   │   └── page.tsx     # Google Login page
│   └── page.tsx         # Home or dashboard page
├── components/          # Reusable React components
├── public/
├── package.json
└── README.md
```

You can adjust the structure as you learn and refactor.

## Environment Variables

Create `.env.local` in the `frontend/` directory, for example:

```env
NEXT_PUBLIC_GOOGLE_CLIENT_ID=your-google-client-id.apps.googleusercontent.com
NEXT_PUBLIC_BACKEND_URL=http://localhost:8080
```

- `NEXT_PUBLIC_GOOGLE_CLIENT_ID` must match the one used by the backend for verification.
- `NEXT_PUBLIC_BACKEND_URL` is the base URL of your Go backend.

## Running the Frontend

```bash
cd frontend
npm install        # or pnpm / yarn
npm run dev
```

By default, the dev server will run at `http://localhost:3000`.

## Google Login Flow (Frontend)

1. Load the Google Identity Services script:
   - `https://accounts.google.com/gsi/client`
2. Initialize the client with your `NEXT_PUBLIC_GOOGLE_CLIENT_ID`.
3. Render the Google Sign-In button into a DOM element.
4. In the callback, read `response.credential` → this is the **Google ID Token**.
5. Send that token to your backend's `POST /auth/google` endpoint.
6. Receive the backend **application JWT** and store it (e.g., in memory, context, or cookies).
7. Attach this JWT when calling protected APIs.

### Example Login Page (simplified)

```tsx
"use client";

import { useEffect } from "react";

declare global {
  interface Window {
    google?: any;
  }
}

export default function LoginPage() {
  useEffect(() => {
    const script = document.createElement("script");
    script.src = "https://accounts.google.com/gsi/client";
    script.async = true;
    script.defer = true;
    script.onload = () => {
      if (!window.google) return;

      window.google.accounts.id.initialize({
        client_id: process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID!,
        callback: handleCredentialResponse,
      });

      window.google.accounts.id.renderButton(
        document.getElementById("googleSignInDiv"),
        { theme: "outline", size: "large" }
      );
    };
    document.body.appendChild(script);
  }, []);

  const handleCredentialResponse = async (response: any) => {
    const idToken = response.credential;
    const res = await fetch(
      `${process.env.NEXT_PUBLIC_BACKEND_URL}/auth/google`,
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ idToken }),
      }
    );

    if (!res.ok) {
      console.error("Failed to exchange Google ID Token");
      return;
    }

    const data = await res.json();
    console.log("App JWT:", data.accessToken);
    // TODO: store the token (e.g., context, cookie, etc.) and redirect to a protected page
  };

  return (
    <main>
      <h1>Login</h1>
      <div id="googleSignInDiv" />
    </main>
  );
}
```

You can later refactor:

- How you store the JWT (e.g., HTTP-only cookies, React context, Zustand, etc.)
- How you wrap routes/pages that require authentication
- How you handle logout

## Learning / TODO Checklist

- [ ] Create the `/login` page with a Google Sign-In button
- [ ] Connect the login flow to the backend `/auth/google` endpoint
- [ ] Store the application JWT (basic approach is fine for now)
- [ ] Add a simple protected page that requires a valid JWT to load data
- [ ] Improve UI/UX (e.g., using Tailwind CSS or a component library)
- [ ] Add proper error handling and loading states

This frontend is a playground. Feel free to try different patterns for state management, token handling, and routing as you improve the project.
