-- 0027 · Carga inicial de movimientos (paso 7.2).
-- Una ENTRADA "Carga inicial" por insumo con stock, con saldo = stock, para
-- que el stock cuadre con la suma de sus movimientos (USUARIO_ID nulo: en la
-- API sale como "Sistema"). Va aparte de 0026 porque Firebird no deja usar
-- una tabla en la transacción que la crea. El ID sale de GEN_UUID() (v4): en
-- SQL no hay v7 y solo desempata el orden (fecha + id).
INSERT INTO MOVIMIENTO_INSUMO (ID, INSUMO_ID, TIPO, CANTIDAD, SALDO, NOTA, FECHA)
SELECT GEN_UUID(), ID, 'ENTRADA', STOCK_ACTUAL, STOCK_ACTUAL, 'Carga inicial', CURRENT_TIMESTAMP
FROM INSUMO WHERE STOCK_ACTUAL > 0;
