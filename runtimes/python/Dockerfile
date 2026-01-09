# =============================================================================
# SCP Python Runtime - Base image for Python functions
# =============================================================================
FROM python:3.11-slim

LABEL maintainer="SCP Platform"
LABEL description="Python 3.11 runtime for serverless functions"

# Install system dependencies
RUN apt-get update && apt-get install -y --no-install-recommends \
    curl \
    unzip \
    && rm -rf /var/lib/apt/lists/*

# Create non-root user
RUN useradd -m -s /bin/bash runner

# Set up working directory
WORKDIR /app

# Install common Python packages
RUN pip install --no-cache-dir \
    requests \
    boto3 \
    aiohttp \
    pydantic

# Copy the runner script
COPY runner.py /app/runner.py

# Set ownership
RUN chown -R runner:runner /app

USER runner

# Environment variables
ENV PYTHONUNBUFFERED=1
ENV PYTHONDONTWRITEBYTECODE=1

ENTRYPOINT ["python", "/app/runner.py"]
