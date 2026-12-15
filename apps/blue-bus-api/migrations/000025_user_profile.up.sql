ALTER TABLE users
    ADD COLUMN phone text NULL,
    ADD COLUMN language text NULL CONSTRAINT users_language_valid CHECK (language IN ('th', 'en'));
