-- Remover a coluna também remove a constraint users_role_valid.
ALTER TABLE users DROP COLUMN role;
