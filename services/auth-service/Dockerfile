# Pakai Node.js versi ringan
FROM node:18-alpine

# Bikin folder kerja di dalam container
WORKDIR /app

# Copy file resep dulu
COPY package*.json ./

# Install library
RUN npm install

# Copy sisa codingan
COPY . .

# Buka port 3001
EXPOSE 3001

# Jalankan aplikasi
CMD ["node", "index.js"]