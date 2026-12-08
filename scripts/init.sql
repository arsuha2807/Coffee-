CREATE USER menu_user WITH PASSWORD 'menu_pass';
CREATE USER orders_user WITH PASSWORD 'orders_pass';
CREATE DATABASE menu_db OWNER menu_user;
CREATE DATABASE orders_db OWNER orders_user;
