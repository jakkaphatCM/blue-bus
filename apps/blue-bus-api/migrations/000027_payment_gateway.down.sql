-- Dev only: this rollback deletes every Omise payment (gateway = 'omise'),
-- and with them, through ON DELETE CASCADE, their booking_refunds and
-- payment_refunds rows, because the restored schema cannot hold them. Never
-- run it on a database with real Omise payments.
DROP TABLE IF EXISTS payment_refunds;
DROP INDEX IF EXISTS payments_gateway_pending_idx;
DELETE FROM payments WHERE gateway = 'omise';
ALTER TABLE payments DROP CONSTRAINT payments_failure_reason_check;
ALTER TABLE payments ADD CONSTRAINT payments_failure_reason_check CHECK (
    failure_reason IS NULL OR failure_reason IN ('card_declined', 'insufficient_funds', 'bank_unavailable'));
ALTER TABLE payments
    DROP CONSTRAINT payments_outcome_matches_gateway,
    DROP CONSTRAINT payments_gateway_charge_id_key,
    DROP CONSTRAINT payments_gateway_check,
    ALTER COLUMN outcome SET NOT NULL,
    DROP COLUMN gateway_failure_code,
    DROP COLUMN authorize_uri,
    DROP COLUMN gateway_charge_id,
    DROP COLUMN gateway;
