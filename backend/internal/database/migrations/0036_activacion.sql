-- 0036 · Enlace de activación (docs/09 §25). Reemplaza a la contraseña
-- temporal: al dar de alta o restablecer se genera un enlace de un solo uso
-- con el que el usuario elige su contraseña. Del token solo se guarda su
-- SHA-256: si se filtra la tabla, los enlaces no sirven.
CREATE TABLE ACTIVACION (
  ID          BINARY(16) NOT NULL,
  USUARIO_ID  BINARY(16) NOT NULL,
  TOKEN_HASH  CHAR(64)   NOT NULL,
  CREADA_EN   TIMESTAMP WITH TIME ZONE NOT NULL,
  EXPIRA_EN   TIMESTAMP WITH TIME ZONE NOT NULL,
  USADA_EN    TIMESTAMP WITH TIME ZONE,
  CONSTRAINT PK_ACTIVACION PRIMARY KEY (ID),
  CONSTRAINT FK_ACTIVACION_USUARIO FOREIGN KEY (USUARIO_ID) REFERENCES USUARIO (ID),
  CONSTRAINT UQ_ACTIVACION_TOKEN UNIQUE (TOKEN_HASH),
  CONSTRAINT CK_ACTIVACION_VIGENCIA CHECK (EXPIRA_EN > CREADA_EN)
);
