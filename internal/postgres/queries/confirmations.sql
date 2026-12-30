-- name: GetConfirmation :one
SELECT
    appointments.id AS appointment_id,
    appointments.procedure,
    appointments.starts_at,
    appointments.status,
    patients.name AS patient_name,
    clinics.name AS clinic_name,
    clinics.timezone,
    confirmation_links.expires_at
FROM confirmation_links
JOIN appointments ON appointments.id = confirmation_links.appointment_id
JOIN patients ON patients.id = appointments.patient_id
JOIN clinics ON clinics.id = appointments.clinic_id
WHERE confirmation_links.token_hash = $1;

-- name: ConfirmAppointment :exec
UPDATE appointments
SET status = 'confirmed', confirmed_at = now()
WHERE id = $1 AND status = 'scheduled';
