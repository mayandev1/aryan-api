-- Setor (papel) de cada usuário: define quais endpoints ele pode chamar.
-- Usuários que já existem entram como FINANCE (somente leitura), exceto o
-- mais antigo, que vira ADMIN para que o sistema não fique sem administrador.
ALTER TABLE users ADD COLUMN role VARCHAR(20) NOT NULL DEFAULT 'FINANCE';

UPDATE users SET role = 'ADMIN'
WHERE id = (SELECT id FROM users ORDER BY created_at, id LIMIT 1);

-- Sem valor padrão daqui em diante: todo cadastro precisa informar o setor.
ALTER TABLE users ALTER COLUMN role DROP DEFAULT;

ALTER TABLE users ADD CONSTRAINT users_role_valid
    CHECK (role IN ('ADMIN', 'SALES', 'LOGISTICS', 'FINANCE'));
