FROM python:[[ .PythonVersion ]]-slim

ENV PYTHONUNBUFFERED=1 \
    PYTHONDONTWRITEBYTECODE=1 \
    PYTHONPATH=/code \
    PATH="/code/.venv/bin:$PATH"

WORKDIR /code

COPY --from=ghcr.io/astral-sh/uv:latest /uv /usr/local/bin/uv

# Dependencies first for layer caching; the project itself is bind-mounted
# in dev and COPY'd below for standalone images.
COPY pyproject.toml uv.lock* ./
RUN uv sync --no-dev --no-install-project

COPY server ./server

RUN useradd --create-home --uid 10001 appuser \
    && chown -R appuser:appuser /code
USER appuser

EXPOSE 8000

CMD ["python", "-m", "server"]
