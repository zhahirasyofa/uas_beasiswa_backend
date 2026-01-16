# Pakai PHP versi 8.1 dengan Apache Web Server
FROM php:8.1-apache

# Update sistem dan install ekstensi Redis
# pecl install redis -> download driver redis
# docker-php-ext-enable redis -> aktifkan drivernya di php.ini
RUN pecl install redis && docker-php-ext-enable redis

# Aktifkan mod_rewrite (Fitur Apache buat url cantik, jaga-jaga kalau perlu)
RUN a2enmod rewrite

# Copy semua file codingan kita ke folder www (root folder apache)
COPY . /var/www/html/

# Expose port 80 (Port default Apache)
EXPOSE 80