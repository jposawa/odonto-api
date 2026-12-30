-- +goose Up
CREATE TABLE clinics (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL,
    timezone   text NOT NULL DEFAULT 'America/Fortaleza',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE patients (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id  uuid NOT NULL REFERENCES clinics (id),
    name       text NOT NULL,
    phone      text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (clinic_id, id)
);

CREATE TABLE appointments (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id    uuid NOT NULL REFERENCES clinics (id),
    patient_id   uuid NOT NULL,
    procedure    text NOT NULL,
    starts_at    timestamptz NOT NULL,
    status       text NOT NULL DEFAULT 'scheduled'
                 CHECK (status IN ('scheduled', 'confirmed', 'cancelled')),
    confirmed_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    -- Com as duas colunas, o banco impede marcar em uma clínica o paciente de outra.
    FOREIGN KEY (clinic_id, patient_id) REFERENCES patients (clinic_id, id)
);

-- Um horário só pode ter uma consulta. As desmarcadas não contam.
CREATE UNIQUE INDEX appointments_slot
    ON appointments (clinic_id, starts_at)
    WHERE status <> 'cancelled';

CREATE TABLE confirmation_links (
    -- Só o hash: quem ler o banco não consegue montar o link.
    token_hash     bytea PRIMARY KEY,
    appointment_id uuid NOT NULL REFERENCES appointments (id) ON DELETE CASCADE,
    expires_at     timestamptz NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE confirmation_links;
DROP TABLE appointments;
DROP TABLE patients;
DROP TABLE clinics;
