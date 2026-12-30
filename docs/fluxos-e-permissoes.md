# Fluxos e permissões

Complementa o [modelo de dados](modelo-de-dados.md).

Nos diagramas, **verde** não pede login, **azul** pede login e **cinza** é o que o perfil não alcança.

## Paciente

O paciente se divide em dois: quem só abriu o link e quem entrou com a conta.

```mermaid
flowchart TD
    message["Recebe a mensagem da clínica"] --> subject{"Qual é o assunto?"}
    subject -->|"Consulta ou horário vago"| link["Abre o link"]
    link --> answer["Confirma, remarca, desmarca ou aceita o horário"]
    answer --> updated["A agenda da clínica se atualiza"]
    subject -->|"Orçamento ou convite"| login["Entra com o Google"]
    answer -.->|"Quer ver mais"| login
    login --> linked{"A conta já está ligada à ficha?"}
    linked -->|"Sim"| area["Vê consultas, orçamentos, parcelas e histórico"]
    linked -->|"Não, mas abriu um convite válido"| area
    linked -->|"Não"| ask["Pede um convite à clínica"]
    area --> approve["Aprova ou recusa o orçamento"]

    classDef open fill:#e6f4ea,stroke:#2e7d4f,color:#14361f
    classDef logged fill:#e3ecf8,stroke:#1f5fb0,color:#12325c
    classDef denied fill:#eeeeee,stroke:#777777,color:#333333,stroke-dasharray:4
    class message,link,answer,updated open
    class login,area,approve logged
    class ask denied
```

## Recepção

```mermaid
flowchart TD
    login["Entra com o Google"] --> agenda["Agenda do dia"]
    agenda --> pending["Consulta sem confirmação"] --> send["Envia o link ao paciente"]
    agenda --> empty["Horário vago"] --> offer["Oferece a quem não vem há meses"]
    agenda --> arrived["Paciente chegou"] --> presence["Marca a presença"]
    presence --> payment["Registra o pagamento da parcela"]
    agenda -.-> chart["Prontuário e odontograma"]

    classDef logged fill:#e3ecf8,stroke:#1f5fb0,color:#12325c
    classDef denied fill:#eeeeee,stroke:#777777,color:#333333,stroke-dasharray:4
    class login,agenda,pending,send,empty,offer,arrived,presence,payment logged
    class chart denied
```

## Dentista

```mermaid
flowchart TD
    login["Entra com o Google"] --> agenda["Agenda do dia"]
    agenda --> chart["Abre a ficha: alertas, dentes e histórico"]
    chart --> record["Atende e registra o que foi feito"]
    record --> need{"Precisa de tratamento?"}
    need -->|"Não"| back["Combina o retorno"]
    need -->|"Sim"| quote["Monta o orçamento"]
    quote --> sent["Dentista ou recepção envia"]
    sent --> approved["Paciente entra e aprova"]
    approved --> schedule["Recepção marca as consultas"]
    agenda -.-> team["Pagamentos e equipe"]

    classDef logged fill:#e3ecf8,stroke:#1f5fb0,color:#12325c
    classDef denied fill:#eeeeee,stroke:#777777,color:#333333,stroke-dasharray:4
    class login,agenda,chart,record,back,quote,sent,approved,schedule logged
    class team denied
```

## Como a API decide

Toda chamada passa pelas mesmas três perguntas:

1. **Quem é?** O dono de um link válido ou uma conta do Google.
2. **O que pode?** A lista de permissões dessa pessoa. O código pergunta "tem `clinical.view`?", nunca "é dentista?".
3. **Em quais dados?** O link alcança só aquela consulta ou oferta, a conta do paciente só as fichas ligadas a ela, e a equipe só a própria clínica.

## Permissões do paciente

| Permissão | O que permite | Pelo link | Com login |
| --- | --- | :---: | :---: |
| `own_appointments.view` | ver data, hora e clínica | só aquela | todas |
| `own_appointments.answer` | confirmar, remarcar ou desmarcar | só aquela | todas |
| `own_offers.answer` | aceitar ou recusar um horário vago | só aquela | todas |
| `own_quotes.view` | ver orçamentos e parcelas | | ✓ |
| `own_quotes.answer` | aprovar ou recusar um orçamento | | ✓ |
| `own_records.view` | ver histórico e dentes | | ✓ |

São dois perfis, **Paciente pelo link** (`patient_link`) e **Paciente** (`patient`). O primeiro não tem conta: a API o usa quando a chamada chega com um link válido. O procedimento não aparece pelo link, porque é dado de saúde.

## Permissões da equipe

| Permissão | O que permite | Recepção | Auxiliar | Dentista | Administração |
| --- | --- | :---: | :---: | :---: | :---: |
| `schedule.view` | ver a agenda | ✓ | ✓ | ✓ | ✓ |
| `schedule.manage` | marcar, remarcar, oferecer horário e marcar presença | ✓ | | ✓ | ✓ |
| `patients.view` | ver nome e contato | ✓ | ✓ | ✓ | ✓ |
| `patients.manage` | cadastrar, editar e convidar pacientes | ✓ | | ✓ | ✓ |
| `clinical.view` | ver alertas, dentes e histórico | | ✓ | ✓ | |
| `clinical.manage` | registrar atendimento e dentes | | | ✓ | |
| `quotes.view` | ver orçamentos | ✓ | | ✓ | ✓ |
| `quotes.send` | enviar um orçamento pronto | ✓ | | ✓ | ✓ |
| `quotes.manage` | montar e alterar orçamentos | | | ✓ | |
| `payments.view` | ver parcelas | ✓ | | | ✓ |
| `payments.manage` | registrar pagamentos | ✓ | | | ✓ |
| `team.manage` | convidar pessoas e dar perfis | | | | ✓ |
| `clinic.manage` | mudar dados da clínica e preços | | | | ✓ |

Cada coluna é só um **conjunto pronto**. O que vale é a lista final de permissões da pessoa, que soma os perfis dela e as permissões avulsas:

- **Dentista dono:** Dentista + Administração.
- **Quem atende o balcão e também ajuda na cadeira:** Recepção + Auxiliar.
- **Recepção que também monta orçamentos:** Recepção + `quotes.manage` avulsa.

Por isso, mudar um conjunto, criar outro ou combinar dois não mexe no código.
