-- Potongan kuota yang sedang berlaku, satu per reference (tx_id order-service).
-- Membuat potong/kembalikan kuota idempoten saat dipanggil ulang.
CREATE TABLE quota_holds (
    reference  VARCHAR(255) PRIMARY KEY,
    event_id   BIGINT       NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    quantity   BIGINT       NOT NULL CHECK (quantity > 0),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
