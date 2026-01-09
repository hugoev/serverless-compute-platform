# =============================================================================
# SCP Node.js Runtime - Base image for Node.js functions
# =============================================================================
FROM node:20-slim

LABEL maintainer="SCP Platform"
LABEL description="Node.js 20 runtime for serverless functions"

# Install system dependencies
RUN apt-get update && apt-get install -y --no-install-recommends \
    curl \
    unzip \
    && rm -rf /var/lib/apt/lists/*

# Create non-root user
RUN useradd -m -s /bin/bash runner

# Set up working directory
WORKDIR /app

# Copy the runner script
COPY runner.js /app/runner.js
COPY package.json /app/package.json

# Install base dependencies
RUN npm install --production && chown -R runner:runner /app

USER runner

ENV NODE_ENV=production

ENTRYPOINT ["node", "/app/runner.js"]
