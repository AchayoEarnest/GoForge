FROM node:22-bookworm-slim
WORKDIR /web
COPY apps/web/package*.json ./
COPY apps/web/scripts ./scripts
RUN npm ci
COPY apps/web ./
ARG API_URL=http://api:8080
ENV NEXT_TELEMETRY_DISABLED=1
RUN API_URL=$API_URL npm run build
USER node
CMD ["npm", "start"]
