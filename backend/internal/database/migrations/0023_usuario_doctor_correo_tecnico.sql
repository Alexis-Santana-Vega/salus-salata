-- 0023 · Usuarios y portal Doctor (paso 6.1, docs/09 §14).
-- USUARIO.DOCTOR_ID vincula un usuario con rol Doctor a su doctor del
-- catálogo (obligatorio con ese rol y prohibido en otro: lo valida el back).
-- Un doctor tiene a lo más un usuario activo: índice único parcial (con
-- "IS TRUE", como 0021, para que no lo tomen las consultas de ACTIVO = TRUE).
ALTER TABLE USUARIO ADD DOCTOR_ID BINARY(16);
ALTER TABLE USUARIO ADD CONSTRAINT FK_USUARIO_DOCTOR FOREIGN KEY (DOCTOR_ID) REFERENCES DOCTOR (ID);
CREATE UNIQUE INDEX UX_USUARIO_DOCTOR ON USUARIO (DOCTOR_ID) WHERE DOCTOR_ID IS NOT NULL AND ACTIVO IS TRUE;

-- Correo opcional del técnico (contacto en el seguimiento del doctor), en
-- minúsculas y único entre técnicos activos.
ALTER TABLE TECNICO ADD CORREO VARCHAR(254);
CREATE UNIQUE INDEX UX_TECNICO_CORREO ON TECNICO (CORREO) WHERE CORREO IS NOT NULL AND ACTIVO IS TRUE;
