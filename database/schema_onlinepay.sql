CREATE TABLE IF NOT EXISTS online_payments (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    charge_id  INTEGER NOT NULL REFERENCES charges(id) ON DELETE CASCADE,
    payment_id INTEGER REFERENCES payments(id) ON DELETE SET NULL,   -- the payment this created in the fee records
    user_id    INTEGER REFERENCES users(id) ON DELETE SET NULL,      -- who paid (student or parent)
    provider   TEXT NOT NULL,                                        -- "demo" for the built-in practice gateway
    method     TEXT NOT NULL,                                        -- bkash, nagad, rocket or card
    amount     INTEGER NOT NULL,
    reference  TEXT NOT NULL,
    status     TEXT NOT NULL,                                        -- paid or failed
    at         INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_online_payments_charge ON online_payments(charge_id);
