-- Omise test-mode payments: which gateway took the attempt, its charge, and
-- the refund jobs that move money back. Every existing row is a simulator row.
ALTER TABLE payments
    ADD COLUMN gateway text NOT NULL DEFAULT 'simulator',
    ADD COLUMN gateway_charge_id text NULL,
    ADD COLUMN authorize_uri text NULL,
    ADD COLUMN gateway_failure_code text NULL,
    ALTER COLUMN outcome DROP NOT NULL;

ALTER TABLE payments
    ADD CONSTRAINT payments_gateway_check CHECK (gateway IN ('simulator', 'omise')),
    ADD CONSTRAINT payments_gateway_charge_id_key UNIQUE (gateway_charge_id),
    ADD CONSTRAINT payments_outcome_matches_gateway CHECK ((gateway = 'simulator') = (outcome IS NOT NULL));

ALTER TABLE payments DROP CONSTRAINT payments_failure_reason_check;
ALTER TABLE payments ADD CONSTRAINT payments_failure_reason_check CHECK (
    failure_reason IS NULL OR failure_reason IN
    ('card_declined', 'insufficient_funds', 'bank_unavailable', 'expired_card', 'payment_cancelled'));

CREATE INDEX payments_gateway_pending_idx ON payments (callback_next_at)
    WHERE status = 'pending' AND callback_delivered_at IS NULL;

CREATE TABLE payment_refunds (
    id bigserial PRIMARY KEY,
    public_id char(26) NOT NULL UNIQUE,
    payment_id bigint NOT NULL REFERENCES payments (id) ON DELETE CASCADE,
    booking_refund_id bigint NULL UNIQUE REFERENCES booking_refunds (id) ON DELETE CASCADE,
    amount numeric(10, 2) NOT NULL CHECK (amount > 0),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'succeeded', 'failed')),
    gateway_refund_id text NULL,
    attempts integer NOT NULL DEFAULT 0,
    next_at timestamptz NOT NULL,
    leased_until timestamptz NULL,
    last_error text NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX payment_refunds_payment_idx ON payment_refunds (payment_id);
CREATE UNIQUE INDEX payment_refunds_one_whole_per_payment ON payment_refunds (payment_id)
    WHERE booking_refund_id IS NULL;
CREATE INDEX payment_refunds_pending_idx ON payment_refunds (next_at) WHERE status = 'pending';
