-- 0035 · Búsqueda sin acentos (paso 9.5, docs/09 §22).
-- Los nombres de catálogos ya nacieron con COLLATE UNICODE_CI_AI; faltaba el
-- nombre del usuario (0002). Firebird 5 no acepta COLLATE en
-- ALTER COLUMN … TYPE: la colación se cambia pasando la columna a un dominio
-- que la trae. Conserva NOT NULL y los datos; la columna no tiene índices,
-- restricciones ni dependencias que haya que rehacer.
CREATE DOMAIN TEXTO_CI_120 AS VARCHAR(120) CHARACTER SET UTF8 COLLATE UNICODE_CI_AI;
ALTER TABLE USUARIO ALTER COLUMN NOMBRE TYPE TEXTO_CI_120;
