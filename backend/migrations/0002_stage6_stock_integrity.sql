-- KeyStock v2 - Etapa 6
-- Expand only. Execute after backup and after 0001.

ALTER TABLE chaves
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_chaves_deleted_at
    ON chaves (deleted_at);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'chaves_quantidade_nao_negativa'
    ) THEN
        ALTER TABLE chaves
            ADD CONSTRAINT chaves_quantidade_nao_negativa
            CHECK (quantidade >= 0);
    END IF;
END $$;
