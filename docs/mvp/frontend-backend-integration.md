# Experia Frontend/Backend Integration Guide

## Backend

1. Start the API server.
2. Confirm `GET /healthz` returns `{ "status": "ok" }`.
3. Confirm `GET /api/workflows` returns a JSON array.

## Frontend

1. Install dependencies with `pnpm install`.
2. Start the frontend with `pnpm dev`.
3. Set `VITE_API_BASE_URL` if the backend is not on `http://localhost:8080`.

## End-to-end validation

- Create a workflow from the UI.
- Import the sample workflow.
- Move a node on the canvas.
- Edit a node's params.
- Save the canvas.
- Run the workflow.
- Verify the execution history updates.
- Export the workflow JSON.

## Troubleshooting

- If the frontend shows a network error, confirm the API server is running and CORS/network access is available.
- If the sample workflow fails to import, verify the JSON shape matches the shared IR schema.
- If run history is empty, run a workflow from the UI first.
