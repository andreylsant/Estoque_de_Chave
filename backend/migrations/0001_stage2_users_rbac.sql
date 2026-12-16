-- KeyStock v2 - Etapa 2
-- Migrations expand/contract. Execute somente após backup do banco.

CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(32) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    senha_hash VARCHAR(255) NOT NULL,
    role VARCHAR(32) NOT NULL DEFAULT 'funcionario',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    report_access BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS invitations (
    id VARCHAR(32) PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    token_hash VARCHAR(64) NOT NULL UNIQUE,
    role VARCHAR(32) NOT NULL,
    report_access BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMP NOT NULL,
    used_at TIMESTAMP NULL,
    revoked_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Preserva os logins existentes durante a fase de expansão.
DO $$
BEGIN
    IF to_regclass('public.logins') IS NOT NULL THEN
        INSERT INTO users (id, name, email, senha_hash, role, active, report_access)
        SELECT
            id,
            split_part(email, '@', 1),
            email,
            senha,
            CASE WHEN email = 'andreysantos@chipcode.com' THEN 'administrador' ELSE 'funcionario' END,
            TRUE,
            FALSE
        FROM logins
        ON CONFLICT (email) DO NOTHING;
    END IF;
END $$;
