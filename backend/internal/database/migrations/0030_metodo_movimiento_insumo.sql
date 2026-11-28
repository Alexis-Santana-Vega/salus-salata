-- 0030 · Método de captura de las entradas de insumo (paso 8.1, docs/09 §17).
-- MANUAL (tecleada) o ESCANEO (leída con el lector). Solo las entradas
-- registradas desde la Fase 8 lo llevan; las anteriores, la carga inicial y
-- los demás tipos de movimiento quedan en NULL.
ALTER TABLE MOVIMIENTO_INSUMO ADD METODO VARCHAR(7);

ALTER TABLE MOVIMIENTO_INSUMO ADD CONSTRAINT CK_MOVIMIENTO_INSUMO_METODO
  CHECK (METODO IS NULL OR (TIPO = 'ENTRADA' AND METODO IN ('MANUAL', 'ESCANEO')));
