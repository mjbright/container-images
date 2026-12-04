FROM python:3.12-slim

WORKDIR /app
RUN pip install --no-cache-dir kubernetes

COPY app.py .

ENV PYTHONUNBUFFERED=1
CMD ["python3", "/app/app.py"]
