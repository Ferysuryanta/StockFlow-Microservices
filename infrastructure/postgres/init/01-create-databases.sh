
#!/bin/bash

set -e

echo "Initializing StockFlow databases..."

psql -v ON_ERROR_STOP=1 \
    --username "$POSTGRES_USER" \
    --dbname "$POSTGRES_DB" \
    -v catalog_db="$CATALOG_DB" \
    -v catalog_user="$CATALOG_DB_USER" \
    -v catalog_password="$CATALOG_DB_PASSWORD" \
    -v inventory_db="$INVENTORY_DB" \
    -v inventory_user="$INVENTORY_DB_USER" \
    -v inventory_password="$INVENTORY_DB_PASSWORD" \
    -v order_db="$ORDER_DB" \
    -v order_user="$ORDER_DB_USER" \
    -v order_password="$ORDER_DB_PASSWORD" <<'EOSQL'

CREATE ROLE :"catalog_user"
    LOGIN PASSWORD :'catalog_password';

CREATE DATABASE :"catalog_db"
    OWNER :"catalog_user";

CREATE ROLE :"inventory_user"
    LOGIN PASSWORD :'inventory_password';

CREATE DATABASE :"inventory_db"
    OWNER :"inventory_user";

CREATE ROLE :"order_user"
    LOGIN PASSWORD :'order_password';

CREATE DATABASE :"order_db"
    OWNER :"order_user";

EOSQL

echo "StockFlow databases initialized successfully."
