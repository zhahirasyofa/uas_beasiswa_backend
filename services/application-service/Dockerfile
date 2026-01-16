# Pakai Python versi ringan (Slim)
FROM python:3.9-slim

WORKDIR /app

# Copy requirements dan install dulu (biar cache-nya jalan)
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Copy sisa codingan
COPY . .

# Port 3003
EXPOSE 3003

# Jalankan server uvicorn
# host 0.0.0.0 artinya bisa diakses dari luar container
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "3003"]