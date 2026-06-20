# ---- build stage ----
FROM oven/bun:1.3 AS build
WORKDIR /app

# Install dependencies (cached on lockfile).
COPY package.json bun.lock* bun.lockb* ./
RUN bun install --frozen-lockfile

# Build the SvelteKit app (adapter-node -> build/).
# Public URLs are read at runtime via $env/dynamic/public, so no build args needed.
COPY . .
RUN bun run build

# Keep only production dependencies for the runtime image.
# --ignore-scripts skips the `prepare` (svelte-kit sync) hook, which is a
# dev-only step and isn't needed once the app is built.
RUN rm -rf node_modules && bun install --frozen-lockfile --production --ignore-scripts

# ---- runtime stage ----
FROM oven/bun:1.3-slim AS runtime
WORKDIR /app
ENV NODE_ENV=production
ENV PORT=3000
ENV HOST=0.0.0.0

COPY --from=build /app/build ./build
COPY --from=build /app/node_modules ./node_modules
COPY --from=build /app/package.json ./package.json

EXPOSE 3000
USER bun
CMD ["bun", "build/index.js"]
