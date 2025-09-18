-- +goose Up
-- +goose StatementBegin
with new_user as (
	INSERT INTO users (
	    is_superuser, name, username, email, password_hash,
	    email_verified, avatar_url, phone_number, whatsapp_number,
	    created_at, updated_at, deleted_at
	) values (false, 'Jane Doe', 'jdoe', 'jane.doe@email.com',
	 '$2b$12$EixZaYVK1fsbw1ZfbX3OXePaWxn96p4TNTNlKVL/6CG7QECyZn8JC',
	 true, 'https://avatars.example.com/jane.jpg', '+1-555-0102', '+1-555-0102',
	 '2023-02-20 14:25:00+00', '2024-02-20 16:45:00+00', null)
	returning id
),
new_schedule as (
	INSERT INTO schedules (
    	user_id, name, type, status, start_date, start_time, end_date, end_time,
        schedule_expiry_date, start_day, interval, interval_unit, grace_period,
        max_missed_occurrences, latitude, longitude, address, city, region, state,
        postcode, country, timezone, gmap_iframe, level, description, video_url,
        thumbnail_url, notes, created_at, updated_at
	)
	select * from (
        -- Schedule 1: Morning Fitness Routine (one time)
        select
            new_user.id,
            'Morning Meeting',
            'one-time'::schedule_type_enum,
            'active'::schedule_status_enum,
            '2025-01-15 09:00:00+08'::timestamptz,
            '09:00:00+08'::timetz,
            '2025-01-15 10:00:00+08'::timestamptz,
            '10:00:00+08'::timetz,
            NULL,
            NULL,
            NULL::schedule_interval_enum,
            NULL,
            30,
            0,
            -6.1751,
            106.8650,
            'Jl. Sudirman No. 1',
            'Jakarta',
            'Jakarta',
            'DKI Jakarta',
            '10110',
            'Indonesia',
            'Asia/Makassar',
            '<iframe>...</iframe>',
            'medium'::schedule_level_enum,
            'Morning Fitness Routine',
            NULL,
            NULL,
            NULL,
            '2025-09-18 12:00:00+08'::timestamptz,
            '2025-09-18 12:00:00+08'::timestamptz
        from new_user

        UNION ALL

		-- Schedule 2: Weekly Team Meeting
		select
		    new_user.id,
			'Weekly Maintenance',
            'periodic'::schedule_type_enum,
            'active'::schedule_status_enum,
            '2025-01-15 00:00:00+08'::timestamptz,
            '09:00:00+08'::timetz,
            '2025-01-15 10:00:00+08'::timestamptz,
            '10:00:00+08'::timetz,
            '2025-12-31 23:59:59+08'::timestamptz,
            3,
            'week'::schedule_interval_enum,
            1,
            60,
            5,
            -6.1751,
            106.8650,
            'Jl. Sudirman No. 1',
            'Jakarta',
            'Jakarta',
            'DKI Jakarta',
            '10110',
            'Indonesia',
            'Asia/Makassar',
            '<iframe>...</iframe>',
            'high'::schedule_level_enum,
            'Weekly server maintenance check',
            NULL,
            NULL,
            NULL,
            '2025-09-18 12:00:00+08'::timestamptz,
            '2025-09-18 12:00:00+08'::timestamptz
		from new_user

		UNION ALL

		-- Schedule 3: Doctor Appointment (new one-time)
        select
            new_user.id,
            'Doctor Appointment',
            'one-time'::schedule_type_enum,
            'pending'::schedule_status_enum,
            '2025-11-15 09:00:00+08'::timestamptz,
            '15:00:00+08'::timetz,
            '2025-11-15 10:00:00+08'::timestamptz,
            '16:00:00+08'::timetz,
            NULL,
            NULL,
            NULL::schedule_interval_enum,
            NULL,
            30,
            0,
            -6.2000,
            106.8167,
            'Jl. Thamrin No. 2',
            'Jakarta',
            'Jakarta',
            'DKI Jakarta',
            '10230',
            'Indonesia',
            'Asia/Jakarta',
            '<iframe>...</iframe>',
            'low'::schedule_level_enum,
            'Routine medical check-up with Dr. Smith',
            NULL,
            NULL,
            NULL,
            '2025-09-18 12:30:00+08'::timestamptz,
            '2025-09-18 12:30:00+08'::timestamptz
        from new_user
	) schedules_data
	returning id
)
INSERT INTO tasks (
    schedule_id, name, description, status, completed_at, cancelled_at,
    notes, created_at, updated_at
)
SELECT * FROM (
    -- Tasks for Morning Fitness Routine (Schedule 1)
    SELECT
        s.id, 'Warm-up Stretches',
        'Complete 10-minute full body stretching routine to prepare muscles for workout',
        'completed'::task_status_enum,
        '2024-01-15 06:05:00+00'::timestamptz, NULL::timestamptz,
        'Focused on hamstrings and shoulders. Feeling more flexible today.',
        '2024-01-15 06:00:00+00'::timestamptz, '2024-01-15 06:05:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 0)

    UNION ALL

    SELECT
        s.id, 'Cardio Session',
        '20-minute high-intensity cardio workout including burpees, jumping jacks, and mountain climbers',
        'completed'::task_status_enum,
        '2024-01-15 06:25:00+00'::timestamptz, NULL::timestamptz,
        'Heart rate reached target zone of 150-160 bpm. Great sweat session!',
        '2024-01-15 06:05:00+00'::timestamptz, '2024-01-15 06:25:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 0)

    UNION ALL

    SELECT
        s.id, 'Strength Training',
        'Upper body strength training focusing on push-ups, planks, and resistance exercises',
        'in_progress'::task_status_enum,
        NULL::timestamptz,
        NULL::timestamptz,
        'Started with 3 sets of push-ups, need to complete plank routine',
        '2024-01-15 06:25:00+00'::timestamptz, '2024-01-15 06:30:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 0)

    UNION ALL

    SELECT
        s.id, 'Cool-down Stretching',
        'Final 10-minute cool-down stretching and breathing exercises',
        'not_started'::task_status_enum,
        NULL::timestamptz,
        NULL::timestamptz,
        NULL::text,
        '2024-01-15 06:50:00+00'::timestamptz, '2024-01-15 06:50:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 0)

    UNION ALL

    -- Tasks for Weekly Team Standup (Schedule 2)
    SELECT
        s.id, 'Review Sprint Progress',
        'Review completed tasks from current sprint and update progress in project management tool',
        'completed'::task_status_enum,
        '2024-01-08 09:15:00+00'::timestamptz, NULL::timestamptz,
        'Sprint is 80% complete. All major features are done, working on bug fixes.',
        '2024-01-08 09:00:00+00'::timestamptz, '2024-01-08 09:15:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 1)

    UNION ALL

    SELECT
        s.id, 'Discuss Blockers',
        'Identify and discuss any blockers or impediments affecting team productivity',
        'completed'::task_status_enum,
        '2024-01-08 09:30:00+00'::timestamptz, NULL::timestamptz,
        'Database performance issue resolved. Waiting for QA feedback on feature X.',
        '2024-01-08 09:15:00+00'::timestamptz, '2024-01-08 09:30:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 1)

    UNION ALL

    SELECT
        s.id, 'Plan Upcoming Tasks',
        'Plan and assign tasks for the upcoming week based on sprint goals',
        'completed'::task_status_enum,
        '2024-01-08 09:45:00+00'::timestamptz, NULL::timestamptz,
        'Assigned 3 new tasks. Focus on testing and deployment preparation.',
        '2024-01-08 09:30:00+00'::timestamptz, '2024-01-08 09:45:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 1)

    UNION ALL

    SELECT
        s.id, 'Team Sync Updates',
        'Share individual updates and coordinate cross-team dependencies',
        'completed'::task_status_enum,
        '2024-01-08 10:00:00+00'::timestamptz, NULL::timestamptz,
        'Good alignment across teams. Marketing needs API docs by Friday.',
        '2024-01-08 09:45:00+00'::timestamptz, '2024-01-08 10:00:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 1)

    UNION ALL

    -- Tasks for Doctor Appointment (Schedule 3)
    SELECT
        s.id, 'Check Vitals',
        'Nurse to check blood pressure, temperature, and weight before consultation',
        'completed'::task_status_enum,
        '2025-02-05 07:05:00+00'::timestamptz, NULL::timestamptz,
        'Blood pressure 120/80, weight 65kg, all normal',
        '2025-02-05 07:00:00+00'::timestamptz, '2025-02-05 07:05:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 2)

    UNION ALL

    SELECT
        s.id, 'Doctor Consultation',
        'Meet with Dr. Smith to review lab results and overall health check',
        'not_started'::task_status_enum,
        NULL::timestamptz, NULL::timestamptz,
        NULL,
        '2025-02-05 07:10:00+00'::timestamptz, '2025-02-05 07:10:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 2)

) task_data;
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
