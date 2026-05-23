-- Sample database used by tests and the README.
CREATE TABLE customers (
    id    INTEGER PRIMARY KEY,
    name  TEXT NOT NULL,
    email TEXT
);

CREATE TABLE orders (
    id          INTEGER PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id),
    total       REAL    NOT NULL,
    placed_at   TEXT    NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX orders_customer_idx ON orders(customer_id);

INSERT INTO customers (id, name, email) VALUES
    (1, 'Ada Lovelace',     'ada@analyt.ical'),
    (2, 'Grace Hopper',     'grace@cobol.dev'),
    (3, 'Margaret Hamilton','m@apollo.gov');

INSERT INTO orders (customer_id, total) VALUES
    (1, 99.95),
    (1, 12.00),
    (2, 250.00),
    (3, 13.37);
