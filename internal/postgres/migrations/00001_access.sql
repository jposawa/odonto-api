-- +goose Up
CREATE TABLE users (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Vazio até o primeiro login de quem foi convidado pelo e-mail.
    auth_uid    text UNIQUE,
    name        text NOT NULL,
    email       text NOT NULL UNIQUE CHECK (email = lower(email)),
    phone       text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    disabled_at timestamptz
);

CREATE TABLE clinics (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL,
    timezone   text NOT NULL DEFAULT 'America/Fortaleza',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE clinic_members (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   uuid NOT NULL REFERENCES clinics (id),
    user_id     uuid NOT NULL REFERENCES users (id),
    created_at  timestamptz NOT NULL DEFAULT now(),
    disabled_at timestamptz,
    UNIQUE (clinic_id, user_id),
    -- Permite que outras tabelas exijam que o membro seja da mesma clínica.
    UNIQUE (clinic_id, id)
);
CREATE INDEX clinic_members_user ON clinic_members (user_id);

-- As permissões que o código conhece. As mesmas chaves estão em internal/access/permission.go.
CREATE TABLE permissions (
    key         text PRIMARY KEY,
    description text NOT NULL
);

-- Um perfil é só um conjunto pronto de permissões. O código nunca pergunta pelo perfil.
CREATE TABLE roles (
    id    text PRIMARY KEY,
    name  text NOT NULL,
    scope text NOT NULL CHECK (scope IN ('clinic', 'patient', 'link'))
);

CREATE TABLE role_permissions (
    role_id        text NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission_key text NOT NULL REFERENCES permissions (key),
    PRIMARY KEY (role_id, permission_key)
);

CREATE TABLE clinic_member_roles (
    member_id uuid NOT NULL REFERENCES clinic_members (id) ON DELETE CASCADE,
    role_id   text NOT NULL REFERENCES roles (id),
    PRIMARY KEY (member_id, role_id)
);

-- Permissões avulsas, dadas direto à pessoa, além das que vêm dos perfis.
CREATE TABLE clinic_member_permissions (
    member_id      uuid NOT NULL REFERENCES clinic_members (id) ON DELETE CASCADE,
    permission_key text NOT NULL REFERENCES permissions (key),
    PRIMARY KEY (member_id, permission_key)
);

-- A lista final de cada pessoa. A soma é feita só aqui; UNION já tira as repetidas.
CREATE VIEW member_effective_permissions AS
SELECT clinic_member_roles.member_id, role_permissions.permission_key
FROM clinic_member_roles
JOIN role_permissions ON role_permissions.role_id = clinic_member_roles.role_id
UNION
SELECT member_id, permission_key
FROM clinic_member_permissions;

INSERT INTO permissions (key, description) VALUES
    ('schedule.view',   'Ver a agenda'),
    ('schedule.manage', 'Marcar, remarcar, oferecer horário e marcar presença'),
    ('patients.view',   'Ver nome e contato dos pacientes'),
    ('patients.manage', 'Cadastrar, editar e convidar pacientes'),
    ('clinical.view',   'Ver alertas, dentes e histórico'),
    ('clinical.manage', 'Registrar atendimento e dentes'),
    ('quotes.view',     'Ver orçamentos'),
    ('quotes.send',     'Enviar um orçamento pronto'),
    ('quotes.manage',   'Montar e alterar orçamentos'),
    ('payments.view',   'Ver parcelas'),
    ('payments.manage', 'Registrar pagamentos'),
    ('team.manage',     'Convidar pessoas e dar perfis'),
    ('clinic.manage',   'Mudar dados da clínica e preços');

INSERT INTO roles (id, name, scope) VALUES
    ('reception', 'Recepção',      'clinic'),
    ('assistant', 'Auxiliar',      'clinic'),
    ('dentist',   'Dentista',      'clinic'),
    ('admin',     'Administração', 'clinic');

INSERT INTO role_permissions (role_id, permission_key)
SELECT role_id, unnest(permission_keys)
FROM (VALUES
    ('reception', ARRAY['schedule.view', 'schedule.manage', 'patients.view', 'patients.manage',
                        'quotes.view', 'quotes.send', 'payments.view', 'payments.manage']),
    ('assistant', ARRAY['schedule.view', 'patients.view', 'clinical.view']),
    ('dentist',   ARRAY['schedule.view', 'schedule.manage', 'patients.view', 'patients.manage',
                        'clinical.view', 'clinical.manage', 'quotes.view', 'quotes.send', 'quotes.manage']),
    ('admin',     ARRAY['schedule.view', 'schedule.manage', 'patients.view', 'patients.manage',
                        'quotes.view', 'quotes.send', 'payments.view', 'payments.manage',
                        'team.manage', 'clinic.manage'])
) AS premade (role_id, permission_keys);

-- +goose Down
DROP VIEW member_effective_permissions;
DROP TABLE clinic_member_permissions, clinic_member_roles, role_permissions, roles, permissions,
    clinic_members, clinics, users;
