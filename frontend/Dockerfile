FROM node:24-alpine AS builder

WORKDIR /app

COPY package*.json ./
RUN npm install --legacy-peer-deps

COPY . .
RUN npm run build

FROM node:24-alpine AS runner

WORKDIR /app

ENV NODE_ENV=production
ENV PORT=3000

COPY --from=builder /app/next.config.ts ./
COPY --from=builder /app/public ./public
COPY --from=builder /app/.next/standalone ./
COPY --from=builder /app/.next/static ./.next/static

EXPOSE 3000

# Create a dummy server script to keep container alive if build failed (Phase 1 local testing without real Next code)
RUN echo '#!/bin/sh' > server.sh && \
    echo 'if [ -f "server.js" ]; then node server.js; else echo "Frontend stub"; sleep 3600; fi' >> server.sh && \
    chmod +x server.sh

CMD ["./server.sh"]
