# Modelo de dados

Proposta para revisão. Nada daqui foi criado no banco ainda: cada parte vira migração no pull request que usar aquelas tabelas.

Os nomes seguem o código, em inglês. **PK** é a chave primária, **FK** aponta para outra tabela e **UK** não pode repetir.

## Visão geral

```mermaid
erDiagram
    users ||--o{ clinic_members : "trabalha como"
    clinics ||--o{ clinic_members : "tem na equipe"
    users ||--o{ patient_access : "acessa por"
    patients ||--o{ patient_access : "é acessado por"
    clinics ||--o{ patients : "atende"
    patients ||--o{ appointments : "marca"
    clinic_members ||--o{ appointments : "atende"
    patients ||--o{ clinical_notes : "tem no prontuário"
    patients ||--o{ tooth_records : "tem no odontograma"
    patients ||--o{ quotes : "recebe"
    quotes ||--|{ quote_items : "contém"
    quotes ||--o{ installments : "é pago em"
```

A ideia central: **`users` é a pessoa que entra no sistema, e o que ela pode fazer vem do vínculo dela**, não de um tipo fixo na conta. A mesma pessoa pode ser dentista em uma clínica e paciente em outra, com um login só.

## 1. Usuários e permissões

```mermaid
erDiagram
    users ||--o{ clinic_members : "trabalha como"
    clinics ||--o{ clinic_members : "tem na equipe"
    clinic_members ||--|{ clinic_member_roles : "recebe"
    roles ||--o{ clinic_member_roles : "é dado a"
    roles ||--|{ role_permissions : "reúne"
    permissions ||--o{ role_permissions : "entra em"
    users ||--o{ patient_access : "acessa por"
    patients ||--o{ patient_access : "é acessado por"
    roles ||--o{ patient_access : "define o acesso"

    users {
        uuid id PK
        text auth_uid UK "id no Firebase; vazio até o primeiro login"
        text name
        text email UK
        text phone "opcional"
        timestamptz created_at
        timestamptz disabled_at "opcional"
    }
    clinics {
        uuid id PK
        text name
        text timezone
        timestamptz created_at
    }
    clinic_members {
        uuid id PK
        uuid clinic_id FK
        uuid user_id FK
        timestamptz created_at
        timestamptz disabled_at "opcional"
    }
    clinic_member_roles {
        uuid member_id PK, FK
        text role_id PK, FK
    }
    roles {
        text id PK "dentist, reception..."
        text name "Dentista, Recepção..."
        text scope "clinic ou patient"
    }
    permissions {
        text key PK "schedule.view..."
        text description
    }
    role_permissions {
        text role_id PK, FK
        text permission_key PK, FK
    }
    patients {
        uuid id PK
        uuid clinic_id FK
        text name
        text phone
        date birth_date "opcional"
        text clinical_alert "opcional, dado de saúde"
        timestamptz created_at
    }
    patient_access {
        uuid patient_id PK, FK
        uuid user_id PK, FK
        text role_id FK
        text relationship "self ou guardian"
        timestamptz created_at
    }
```

- **Senha não fica aqui.** O Firebase confirma quem é a pessoa, e `auth_uid` liga essa identidade ao nosso `users.id`. O resto do banco só conhece o nosso id, então trocar de provedor de login mexe em uma coluna.
- **`patients` é a ficha, `users` é a conta.** A recepção cadastra o paciente só com nome e telefone, e a conta pode vir depois, ou nunca. Um responsável pode acessar as fichas dos filhos com uma conta só.
- **Convite de equipe:** a clínica cria o `users` com o e-mail, e `auth_uid` é preenchido no primeiro login. A API só faz essa ligação se o Firebase disser que o e-mail foi verificado.

### Permissões e perfis iniciais

O código pergunta sempre pela permissão ("pode `clinical.view`?"), nunca pelo perfil. Quem tem dois perfis soma as permissões dos dois.

| Permissão | Administração | Dentista | Recepção |
| --- | :---: | :---: | :---: |
| `schedule.view`, `schedule.manage` | ✓ | ✓ | ✓ |
| `patients.view`, `patients.manage` | ✓ | ✓ | ✓ |
| `clinical.view`, `clinical.manage` | | ✓ | |
| `quotes.view` | ✓ | ✓ | ✓ |
| `quotes.manage` | ✓ | ✓ | |
| `payments.view`, `payments.manage` | ✓ | | ✓ |
| `team.manage`, `clinic.manage` | ✓ | | |

Um dentista dono da clínica recebe **Administração + Dentista**.

O perfil **Paciente** tem permissões próprias: `own_appointments.view`, `own_appointments.answer`, `own_quotes.view`, `own_quotes.answer` e `own_records.view`.

Permissão sozinha não basta: ela diz **o que** a pessoa pode fazer, e o vínculo diz **em quais dados**. Toda consulta filtra pela clínica de `clinic_members` ou pela ficha de `patient_access`.

## 2. Agenda e links

```mermaid
erDiagram
    patients ||--o{ appointments : "marca"
    clinic_members ||--o{ appointments : "atende"
    patients ||--o{ slot_offers : "recebe"
    clinic_members ||--o{ slot_offers : "atenderia"
    slot_offers |o--o| appointments : "aceita, vira"
    appointments |o--o{ access_links : "abre por"
    slot_offers |o--o{ access_links : "abre por"
    patients |o--o{ access_links : "é convidado por"

    appointments {
        uuid id PK
        uuid clinic_id FK
        uuid patient_id FK
        uuid dentist_id FK "clinic_members"
        text procedure
        timestamptz starts_at
        timestamptz ends_at
        text status "scheduled, confirmed, in_progress, done, no_show, cancelled"
        timestamptz confirmed_at "opcional"
        timestamptz created_at
    }
    slot_offers {
        uuid id PK
        uuid clinic_id FK
        uuid patient_id FK
        uuid dentist_id FK "clinic_members"
        timestamptz starts_at
        timestamptz ends_at
        text status "sent, accepted, declined"
        uuid appointment_id FK, UK "opcional"
        timestamptz created_at
    }
    access_links {
        bytea token_hash PK "o link em si não é guardado"
        uuid appointment_id FK "só um dos três"
        uuid offer_id FK "só um dos três"
        uuid patient_id FK "só um dos três, convite"
        timestamptz expires_at
        timestamptz used_at "opcional"
        timestamptz created_at
    }
```

- **O banco recusa** duas consultas sobrepostas do mesmo dentista e uma consulta que misture paciente de uma clínica com dentista de outra. Não depende de a API lembrar de conferir.
- `slot_offers` é o horário vago oferecido a um paciente. Se dois aceitarem o mesmo, só o primeiro consegue.
- **Como a conta chega à ficha certa:** a clínica envia um convite, que é um `access_links` com `patient_id`, ao telefone da ficha. Quem abre e entra com a própria conta ganha a linha em `patient_access`. O convite vale uma vez só. Digitar nome ou telefone nunca libera uma ficha.

### O que abre sem login

| Ação do paciente | Link basta | Precisa entrar |
| --- | :---: | :---: |
| Confirmar ou desmarcar a consulta | ✓ | |
| Aceitar ou recusar um horário vago | ✓ | |
| Ver e aprovar orçamento | | ✓ |
| Ver histórico, dentes e parcelas | | ✓ |

O link mostra só a clínica, o primeiro nome, a data e a hora. Quem o receber por engano não descobre nada sobre o tratamento.

## 3. Prontuário, orçamento e parcelas

```mermaid
erDiagram
    patients ||--o{ clinical_notes : "tem"
    appointments |o--o{ clinical_notes : "gera"
    clinic_members ||--o{ clinical_notes : "escreve"
    patients ||--o{ tooth_records : "tem"
    clinic_members ||--o{ tooth_records : "registra"
    patients ||--o{ quotes : "recebe"
    clinic_members ||--o{ quotes : "monta"
    users |o--o{ quotes : "responde"
    quotes ||--|{ quote_items : "contém"
    treatments ||--o{ quote_items : "serve de base a"
    quotes ||--o{ installments : "é pago em"

    clinical_notes {
        uuid id PK
        uuid clinic_id FK
        uuid patient_id FK
        uuid author_id FK "clinic_members"
        uuid appointment_id FK "opcional"
        text body
        timestamptz created_at
    }
    tooth_records {
        uuid id PK
        uuid clinic_id FK
        uuid patient_id FK
        uuid author_id FK "clinic_members"
        smallint tooth "numeração FDI"
        text condition "healthy, cavity, restored, root_canal, crown, implant, missing"
        timestamptz created_at
    }
    treatments {
        uuid id PK
        uuid clinic_id FK
        text name
        integer price_cents
        timestamptz archived_at "opcional"
    }
    quotes {
        uuid id PK
        uuid clinic_id FK
        uuid patient_id FK
        uuid author_id FK "clinic_members"
        text status "draft, sent, approved, declined"
        timestamptz sent_at "opcional"
        timestamptz answered_at "opcional"
        uuid answered_by FK "opcional, users"
        timestamptz created_at
    }
    quote_items {
        uuid id PK
        uuid clinic_id FK
        uuid quote_id FK
        uuid treatment_id FK
        text name "copiado de treatments"
        integer price_cents "copiado de treatments"
        smallint tooth "opcional"
        timestamptz done_at "opcional"
    }
    installments {
        uuid id PK
        uuid quote_id FK
        smallint number UK "não repete no mesmo orçamento"
        date due_on
        integer amount_cents
        timestamptz paid_at "opcional"
    }
```

- **O prontuário só cresce.** Corrigir é escrever um registro novo, sem apagar o anterior. A situação atual de um dente é o registro mais recente dele.
- **O item do orçamento copia nome e preço.** Reajustar o catálogo não muda o que já foi enviado ou aprovado.
- **Dinheiro em centavos, como número inteiro**, para não ter erro de arredondamento.
- "Última visita" e "parcelas pagas" não são colunas: saem de `appointments` e `installments`.

## Fora por enquanto

Perfis criados pela própria clínica, registro de quem viu cada prontuário, radiografias e anexos, convênios, faces do dente e assinatura digital. Todos entram como tabelas ou colunas novas, sem refazer as de cima.

O registro de quem viu cada prontuário precisa entrar **antes de guardar dados de pacientes reais**.
