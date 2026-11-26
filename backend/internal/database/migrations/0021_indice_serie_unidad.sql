-- 0021 · Índice parcial de la serie de la unidad sin "ACTIVO = TRUE".
-- Firebird 5.0.4 usaba UQ_EQUIPO_UNIDAD_SERIE (WHERE ACTIVO = TRUE AND
-- NUM_SERIE IS NOT NULL) para consultas que solo piden ACTIVO = TRUE, y
-- dejaba fuera las unidades sin serie (p. ej. el tablero las veía libres
-- estando en tránsito). Con "IS TRUE" la condición ya no coincide con la de
-- esas consultas y la regla (serie única entre unidades activas) es la misma.
DROP INDEX UQ_EQUIPO_UNIDAD_SERIE;
CREATE UNIQUE INDEX UX_EQUIPO_UNIDAD_SERIE ON EQUIPO_UNIDAD (NUM_SERIE) WHERE NUM_SERIE IS NOT NULL AND ACTIVO IS TRUE;
