FROM node:22-bookworm-slim
RUN npm install -g typescript@5.9.3 \
 && mkdir -p /opt/types && cd /opt/types && npm install --ignore-scripts @types/node@22.19.1
USER 65534:65534
