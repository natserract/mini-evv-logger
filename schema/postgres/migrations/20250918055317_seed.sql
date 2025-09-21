-- +goose Up
-- +goose StatementBegin
-- insert users
INSERT INTO users
(id, is_superuser, "name", username, email, password_hash, email_verified, avatar_url, phone_number, whatsapp_number, created_at, updated_at, deleted_at)
VALUES('user_iRFGnwaKD3QHH2mV', false, 'Jane Doe', 'jdoe', 'jane.doe@email.com', '$2b$12$EixZaYVK1fsbw1ZfbX3OXePaWxn96p4TNTNlKVL/6CG7QECyZn8JC', true, 'https://avatars.example.com/jane.jpg', '+1-555-0102', '+1-555-0102', '2023-02-20 22:25:00.000', '2024-02-21 00:45:00.000', NULL);

-- insert schedules
INSERT INTO schedules
(id, user_id, "name", "type", status, start_date, start_time, end_date, end_time, schedule_expiry_date, start_day, "interval", interval_unit, grace_period, max_missed_occurrences, latitude, longitude, address, city, region, state, postcode, country, timezone, gmap_iframe, "level", description, video_url, thumbnail_url, notes, created_at, updated_at, deleted_at)
VALUES('sch_Lj6vYOxtJf81G8PgG', 'user_iRFGnwaKD3QHH2mV', 'Workshop', 'one-time'::public.schedule_type_enum, 'cancelled'::public.schedule_status_enum, '2025-09-18 09:00:00.000', '09:00:00', '2025-09-18 12:00:00.000', '12:00:00', NULL, NULL, NULL, NULL, 30, 0, -6.1751, 106.865, 'Jl. Sudirman No. 1', 'Jakarta', 'Jakarta', 'DKI Jakarta', '10110', 'Indonesia', 'Asia/Makassar', '<iframe>...</iframe>', 'low'::public.schedule_level_enum, 'Workshop on process improvement', NULL, NULL, 'Cancelled due to low attendance', '2025-09-18 08:00:00.000', '2025-09-18 08:30:00.000', NULL);
INSERT INTO schedules
(id, user_id, "name", "type", status, start_date, start_time, end_date, end_time, schedule_expiry_date, start_day, "interval", interval_unit, grace_period, max_missed_occurrences, latitude, longitude, address, city, region, state, postcode, country, timezone, gmap_iframe, "level", description, video_url, thumbnail_url, notes, created_at, updated_at, deleted_at)
VALUES('sch_zbM4UwQ1M45Fo02Ij', 'user_iRFGnwaKD3QHH2mV', 'Weekly Maintenance', 'periodic'::public.schedule_type_enum, 'cancelled'::public.schedule_status_enum, '2025-01-15 00:00:00.000', '09:00:00', '2025-01-15 10:00:00.000', '10:00:00', '2025-12-31 23:59:59.000', 3, 'week'::public.schedule_interval_enum, 1, 60, 5, -6.1751, 106.865, 'Jl. Sudirman No. 1', 'Jakarta', 'Jakarta', 'DKI Jakarta', '10110', 'Indonesia', 'Asia/Makassar', '<iframe>...</iframe>', 'high'::public.schedule_level_enum, 'Weekly server maintenance check', NULL, NULL, 'Missed schedule', '2025-09-18 12:00:00.000', '2025-09-20 17:45:00.012', NULL);
INSERT INTO schedules
(id, user_id, "name", "type", status, start_date, start_time, end_date, end_time, schedule_expiry_date, start_day, "interval", interval_unit, grace_period, max_missed_occurrences, latitude, longitude, address, city, region, state, postcode, country, timezone, gmap_iframe, "level", description, video_url, thumbnail_url, notes, created_at, updated_at, deleted_at)
VALUES('sch_usw06crHj0wcCyaqI', 'user_iRFGnwaKD3QHH2mV', 'Doctor Appointment', 'one-time'::public.schedule_type_enum, 'pending'::public.schedule_status_enum, '2025-09-20 23:07:23.790', '23:07:23', '2025-09-20 23:10:23.790', '23:10:23', NULL, NULL, NULL, NULL, 30, 0, -6.2, 106.8167, 'Jl. Thamrin No. 2', 'Jakarta', 'Jakarta', 'DKI Jakarta', '10230', 'Indonesia', 'Asia/Jakarta', '<iframe>...</iframe>', 'low'::public.schedule_level_enum, 'Routine medical check-up with Dr. Smith', NULL, NULL, NULL, '2025-09-18 12:30:00.000', '2025-09-18 12:30:00.000', NULL);
INSERT INTO schedules
(id, user_id, "name", "type", status, start_date, start_time, end_date, end_time, schedule_expiry_date, start_day, "interval", interval_unit, grace_period, max_missed_occurrences, latitude, longitude, address, city, region, state, postcode, country, timezone, gmap_iframe, "level", description, video_url, thumbnail_url, notes, created_at, updated_at, deleted_at)
VALUES('sch_Qt5PyQsSqmMFiZFR8', 'user_iRFGnwaKD3QHH2mV', 'Morning Meeting', 'one-time'::public.schedule_type_enum, 'active'::public.schedule_status_enum, '2025-09-25 09:00:00.000', '09:00:00', '2025-09-25 10:00:00.000', '10:00:00', NULL, NULL, NULL, NULL, 30, 0, -6.1751, 106.865, 'Jl. Sudirman No. 1', 'Jakarta', 'Jakarta', 'DKI Jakarta', '10110', 'Indonesia', 'Asia/Makassar', '<iframe>...</iframe>', 'medium'::public.schedule_level_enum, 'Morning team sync meeting', NULL, NULL, NULL, '2025-09-18 12:00:00.000', '2025-09-20 16:30:00.000', NULL);
INSERT INTO schedules
(id, user_id, "name", "type", status, start_date, start_time, end_date, end_time, schedule_expiry_date, start_day, "interval", interval_unit, grace_period, max_missed_occurrences, latitude, longitude, address, city, region, state, postcode, country, timezone, gmap_iframe, "level", description, video_url, thumbnail_url, notes, created_at, updated_at, deleted_at)
VALUES('sch_8CvlFa8rc8CNBH1Y7', 'user_iRFGnwaKD3QHH2mV', 'Project Kickoff', 'one-time'::public.schedule_type_enum, 'completed'::public.schedule_status_enum, '2025-09-20 09:00:00.000', '09:00:00', '2025-09-20 10:00:00.000', '10:00:00', NULL, NULL, NULL, NULL, 30, 0, -6.1751, 106.865, 'Jl. Sudirman No. 1', 'Jakarta', 'Jakarta', 'DKI Jakarta', '10110', 'Indonesia', 'Asia/Makassar', '<iframe>...</iframe>', 'high'::public.schedule_level_enum, 'Kickoff meeting for new project phase', NULL, NULL, NULL, '2025-09-20 16:30:00.000', '2025-09-20 16:30:00.000', NULL);
INSERT INTO schedules
(id, user_id, "name", "type", status, start_date, start_time, end_date, end_time, schedule_expiry_date, start_day, "interval", interval_unit, grace_period, max_missed_occurrences, latitude, longitude, address, city, region, state, postcode, country, timezone, gmap_iframe, "level", description, video_url, thumbnail_url, notes, created_at, updated_at, deleted_at)
VALUES('sch_dnozJ1bNjOqbZbVP5', 'user_iRFGnwaKD3QHH2mV', 'Client Presentation', 'one-time'::public.schedule_type_enum, 'pending'::public.schedule_status_enum, '2025-09-20 10:00:00.000', '10:00:00', '2025-09-20 11:00:00.000', '11:00:00', NULL, NULL, NULL, NULL, 30, 0, -6.1751, 106.865, 'Jl. Sudirman No. 1', 'Jakarta', 'Jakarta', 'DKI Jakarta', '10110', 'Indonesia', 'Asia/Makassar', '<iframe>...</iframe>', 'medium'::public.schedule_level_enum, 'Presentation to client on project updates', NULL, NULL, 'Paused due to client rescheduling request', '2025-09-20 16:30:00.000', '2025-09-20 16:30:00.000', NULL);

-- insert tasks
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_hyIaQQMQVmjmM3DA', 'sch_Qt5PyQsSqmMFiZFR8', 'Prepare Agenda', 'Draft and share meeting agenda with team', 'completed'::public.task_status_enum, '2025-09-24 15:00:00.000', NULL, 'Agenda shared via email', '2025-09-20 16:30:00.000', '2025-09-24 15:00:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_QtWVJdpawoPVq0jK', 'sch_Qt5PyQsSqmMFiZFR8', 'Lead Discussion', 'Facilitate team discussion on project updates', 'not_started'::public.task_status_enum, NULL, NULL, NULL, '2025-09-20 16:30:00.000', '2025-09-20 16:30:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_pg693qFgE6sfLZ0m', 'sch_zbM4UwQ1M45Fo02Ij', 'Review Sprint Progress', 'Review completed tasks from current sprint and update progress in project management tool', 'completed'::public.task_status_enum, '2025-09-15 09:15:00.000', NULL, 'Sprint is 80% complete. All major features are done, working on bug fixes.', '2025-09-15 09:00:00.000', '2025-09-15 09:15:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_xSIPMGslgflVpmyB', 'sch_zbM4UwQ1M45Fo02Ij', 'Discuss Blockers', 'Identify and discuss any blockers or impediments affecting team productivity', 'completed'::public.task_status_enum, '2025-09-15 09:30:00.000', NULL, 'Database performance issue resolved. Waiting for QA feedback on feature X.', '2025-09-15 09:15:00.000', '2025-09-15 09:30:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_8vHUD2byDpWv6tJc', 'sch_zbM4UwQ1M45Fo02Ij', 'Plan Upcoming Tasks', 'Plan and assign tasks for the upcoming week based on sprint goals', 'completed'::public.task_status_enum, '2025-09-15 09:45:00.000', NULL, 'Assigned 3 new tasks. Focus on testing and deployment preparation.', '2025-09-15 09:30:00.000', '2025-09-15 09:45:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_jRbwXok12O7fflPT', 'sch_zbM4UwQ1M45Fo02Ij', 'Team Sync Updates', 'Share individual updates and coordinate cross-team dependencies', 'completed'::public.task_status_enum, '2025-09-15 10:00:00.000', NULL, 'Good alignment across teams. Marketing needs API docs by Friday.', '2025-09-15 09:45:00.000', '2025-09-15 10:00:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_dJRVrw4hgqxiIKiM', 'sch_usw06crHj0wcCyaqI', 'Check Vitals', 'Nurse to check blood pressure, temperature, and weight before consultation', 'not_started'::public.task_status_enum, NULL, NULL, NULL, '2025-09-20 16:30:00.000', '2025-09-20 16:30:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_LUOVv5W0re4WZoWQ', 'sch_usw06crHj0wcCyaqI', 'Doctor Consultation', 'Meet with Dr. Smith to review lab results and overall health check', 'not_started'::public.task_status_enum, NULL, NULL, NULL, '2025-09-20 16:30:00.000', '2025-09-20 16:30:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_ud1v5JmVucpAIFe4', 'sch_8CvlFa8rc8CNBH1Y7', 'Prepare Materials', 'Create presentation slides and project timeline', 'not_started'::public.task_status_enum, NULL, NULL, NULL, '2025-09-20 16:30:00.000', '2025-09-20 16:30:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_fknkE01GjhU0gszt', 'sch_8CvlFa8rc8CNBH1Y7', 'Invite Stakeholders', 'Send meeting invites to all project stakeholders', 'not_started'::public.task_status_enum, NULL, NULL, NULL, '2025-09-20 16:30:00.000', '2025-09-20 16:30:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_7CmwlIVi4xkMXELG', 'sch_dnozJ1bNjOqbZbVP5', 'Update Slides', 'Revise presentation slides based on latest project data', 'in_progress'::public.task_status_enum, NULL, NULL, 'Waiting for final data from analytics team', '2025-09-20 16:30:00.000', '2025-09-20 16:30:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_AGWZeaii400APziR', 'sch_dnozJ1bNjOqbZbVP5', 'Practice Presentation', 'Rehearse presentation delivery with team', 'not_started'::public.task_status_enum, NULL, NULL, NULL, '2025-09-20 16:30:00.000', '2025-09-20 16:30:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_v2OUcWgYBAXmR0S6', 'sch_Lj6vYOxtJf81G8PgG', 'Reserve Venue', 'Book conference room for workshop', 'cancelled'::public.task_status_enum, NULL, '2025-09-18 08:00:00.000', 'Cancelled due to low attendance', '2025-09-17 16:00:00.000', '2025-09-18 08:00:00.000', NULL);
INSERT INTO tasks
(id, schedule_id, "name", description, status, completed_at, cancelled_at, notes, created_at, updated_at, deleted_at)
VALUES('task_j92ypRhLifhgw0B8', 'sch_Lj6vYOxtJf81G8PgG', 'Prepare Materials', 'Develop workshop handouts and slides', 'cancelled'::public.task_status_enum, NULL, '2025-09-18 08:00:00.000', 'Cancelled due to low attendance', '2025-09-17 16:00:00.000', '2025-09-18 08:00:00.000', NULL);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Start a transaction for safety
BEGIN;

-- Truncate users table and cascade to dependent tables
TRUNCATE users CASCADE;

-- Verify all tables are empty
SELECT 'users' as table_name, COUNT(*) as count FROM users
UNION ALL
SELECT 'schedules', COUNT(*) FROM schedules
UNION ALL
SELECT 'tasks', COUNT(*) FROM tasks
UNION ALL
SELECT 'schedule_events', COUNT(*) FROM schedule_events;

COMMIT;
-- +goose StatementEnd
