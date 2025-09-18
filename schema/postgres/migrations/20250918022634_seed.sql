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
    start_day, interval, interval_unit, latitude, longitude, address, city, region,
    state, postcode, country, timezone, gmap_iframe, level, description,
    video_url, thumbnail_url, created_at, updated_at
	)
	select * from (
        -- Schedule 1: Morning Fitness Routine
    	select new_user.id, 'Morning Fitness Routine', 'one-time', 'scheduled',
    	 '2024-01-01 06:00:00+00', '2024-01-01 06:00:00+00', '2024-12-31 07:00:00+00', '2024-01-01 07:00:00+00',
    	 1, 'day', 1, 40.7128, -74.0060, '123 Fitness St', 'New York', 'Manhattan', 'NY', '10001', 'USA',
    	 'America/New_York', '<iframe src="https://www.google.com/maps/embed?pb=!1m18!1m12..." width="600" height="450"></iframe>',
    	 'medium', 'Daily morning workout routine to stay fit and healthy',
    	 'https://youtube.com/watch?v=workout123', 'https://img.youtube.com/vi/workout123/maxresdefault.jpg',
    	 '2024-01-01 00:00:00', '2024-01-01 00:00:00'
        from new_user

        UNION ALL

		-- Schedule 2: Weekly Team Meeting
		select new_user.id, 'Weekly Team Standup', 'periodic'::schedule_type_enum, 'scheduled'::schedule_status_enum,
		 '2024-01-08 09:00:00+00'::timestamptz, '2024-01-08 09:00:00+00'::timestamptz,
		 '2024-06-30 10:00:00+00'::timestamptz, '2024-01-08 10:00:00+00'::timestamptz,
		 1, 'week'::schedule_interval_enum, 1, 37.7749, -122.4194, '456 Tech Ave', 'San Francisco', 'SOMA', 'CA', '94105', 'USA',
		 'America/Los_Angeles', '<iframe src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3153.0196!2d-122.4194!3d37.7749!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!" width="600" height="450"></iframe>',
		 'low'::schedule_level_enum, 'Weekly team standup meeting to discuss project progress, blockers, and upcoming tasks.',
		 'https://youtube.com/watch?v=meeting456', 'https://img.youtube.com/vi/meeting456/maxresdefault.jpg',
		 '2024-01-01 00:00:00'::timestamp, '2024-01-01 00:00:00'::timestamp
		from new_user

		UNION ALL

		-- Schedule 3: Monthly Health Checkup
		select new_user.id, 'Monthly Health Checkup', 'periodic'::schedule_type_enum, 'in_progress'::schedule_status_enum,
		 '2024-01-15 14:00:00+00'::timestamptz, '2024-01-15 14:00:00+00'::timestamptz,
		 '2024-12-31 15:00:00+00'::timestamptz, '2024-01-15 15:00:00+00'::timestamptz,
		 NULL, 'month'::schedule_interval_enum, 1, 34.0522, -118.2437, '789 Health Blvd', 'Los Angeles', 'Downtown', 'CA', '90012', 'USA',
		 'America/Los_Angeles', '<iframe src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3305.2344!2d-118.2437!3d34.0522!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!" width="600" height="450"></iframe>',
		 'high'::schedule_level_enum, 'Monthly comprehensive health checkup including blood work, vital signs, and consultation with healthcare provider.',
		 'https://youtube.com/watch?v=health789', 'https://img.youtube.com/vi/health789/maxresdefault.jpg',
		 '2024-01-01 00:00:00'::timestamp, '2024-01-01 00:00:00'::timestamp
		from new_user

		UNION ALL

		-- Schedule 4: Weekend Yoga Class
		select new_user.id, 'Weekend Yoga Session', 'periodic'::schedule_type_enum, 'in_progress'::schedule_status_enum,
		 '2024-01-06 08:00:00+00'::timestamptz, '2024-01-06 08:00:00+00'::timestamptz,
		 '2024-12-28 09:30:00+00'::timestamptz, '2024-01-06 09:30:00+00'::timestamptz,
		 6, 'week'::schedule_interval_enum, 1, 25.7617, -80.1918, '321 Wellness Way', 'Miami', 'South Beach', 'FL', '33139', 'USA',
		 'America/New_York', '<iframe src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3592.8765!2d-80.1918!3d25.7617!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!" width="600" height="450"></iframe>',
		 'low'::schedule_level_enum, 'Relaxing weekend yoga session focusing on flexibility, mindfulness, and stress relief.',
		 'https://youtube.com/watch?v=yoga321', 'https://img.youtube.com/vi/yoga321/maxresdefault.jpg',
		 '2024-01-01 00:00:00'::timestamp, '2024-01-01 00:00:00'::timestamp
		from new_user

		UNION ALL

		-- Schedule 5: One-time Workshop
		select new_user.id, 'Photography Workshop', 'one-time'::schedule_type_enum, 'scheduled'::schedule_status_enum,
		 '2024-03-15 10:00:00+00'::timestamptz, '2024-03-15 10:00:00+00'::timestamptz,
		 '2024-03-15 16:00:00+00'::timestamptz, '2024-03-15 16:00:00+00'::timestamptz,
		 NULL, NULL, NULL, 41.8781, -87.6298, '987 Creative St', 'Chicago', 'River North', 'IL', '60654', 'USA',
		 'America/Chicago', '<iframe src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d2970.3242!2d-87.6298!3d41.8781!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!" width="600" height="450"></iframe>',
		 'medium'::schedule_level_enum, 'Full-day photography workshop covering composition, lighting, and post-processing techniques.',
		 'https://youtube.com/watch?v=photo987', 'https://img.youtube.com/vi/photo987/maxresdefault.jpg',
		 '2024-01-01 00:00:00'::timestamp, '2024-01-01 00:00:00'::timestamp
		from new_user

		UNION ALL

		-- Schedule 6: Bi-weekly Study Group
		select new_user.id, 'Data Science Study Group', 'periodic'::schedule_type_enum, 'in_progress'::schedule_status_enum,
		 '2024-01-10 18:00:00+00'::timestamptz, '2024-01-10 18:00:00+00'::timestamptz,
		 '2024-08-31 20:00:00+00'::timestamptz, '2024-01-10 20:00:00+00'::timestamptz,
		 3, 'week'::schedule_interval_enum, 2, 47.6062, -122.3321, '555 Learning Lane', 'Seattle', 'Capitol Hill', 'WA', '98102', 'USA',
		 'America/Los_Angeles', '<iframe src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d2689.7432!2d-122.3321!3d47.6062!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!" width="600" height="450"></iframe>',
		 'medium'::schedule_level_enum, 'Bi-weekly study group focusing on machine learning, statistics, and data visualization techniques.',
		 'https://youtube.com/watch?v=study555', 'https://img.youtube.com/vi/study555/maxresdefault.jpg',
		 '2024-01-01 00:00:00'::timestamp, '2024-01-01 00:00:00'::timestamp
		from new_user

		UNION ALL

		-- Schedule 7: Daily Meditation
		select new_user.id, 'Morning Meditation', 'periodic'::schedule_type_enum, 'in_progress'::schedule_status_enum,
		 '2024-01-01 05:30:00+00'::timestamptz, '2024-01-01 05:30:00+00'::timestamptz,
		 '2024-12-31 06:00:00+00'::timestamptz, '2024-01-01 06:00:00+00'::timestamptz,
		 1, 'day'::schedule_interval_enum, 1, 39.7392, -104.9903, '246 Zen Plaza', 'Denver', 'LoDo', 'CO', '80202', 'USA',
		 'America/Denver', '<iframe src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3048.4532!2d-104.9903!3d39.7392!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!" width="600" height="450"></iframe>',
		 'medium'::schedule_level_enum, 'Daily morning meditation practice for mindfulness, stress reduction, and mental clarity.',
		 'https://youtube.com/watch?v=meditate246', 'https://img.youtube.com/vi/meditate246/maxresdefault.jpg',
		 '2024-01-01 00:00:00'::timestamp, '2024-01-01 00:00:00'::timestamp
		from new_user

		UNION ALL

		-- Schedule 8: Quarterly Business Review
		select new_user.id, 'Quarterly Business Review', 'periodic'::schedule_type_enum, 'scheduled'::schedule_status_enum,
		 '2024-04-01 13:00:00+00'::timestamptz, '2024-04-01 13:00:00+00'::timestamptz,
		 '2024-12-31 17:00:00+00'::timestamptz, '2024-04-01 17:00:00+00'::timestamptz,
		 NULL, 'month'::schedule_interval_enum, 3, 30.2672, -97.7431, '135 Business Park', 'Austin', 'Downtown', 'TX', '78701', 'USA',
		 'America/Chicago', '<iframe src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3445.9823!2d-97.7431!3d30.2672!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!" width="600" height="450"></iframe>',
		 'medium'::schedule_level_enum, 'Quarterly comprehensive business review covering performance metrics, goals, and strategic planning.',
		 'https://youtube.com/watch?v=business135', 'https://img.youtube.com/vi/business135/maxresdefault.jpg',
		 '2024-01-01 00:00:00'::timestamp, '2024-01-01 00:00:00'::timestamp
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
        NULL, NULL::timestamptz,
        'Started with 3 sets of push-ups, need to complete plank routine',
        '2024-01-15 06:25:00+00'::timestamptz, '2024-01-15 06:30:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 0)

    UNION ALL

    SELECT
        s.id, 'Cool-down Stretching',
        'Final 10-minute cool-down stretching and breathing exercises',
        'not_started'::task_status_enum,
        NULL, NULL::timestamptz,
        NULL,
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

    -- Tasks for Monthly Health Checkup (Schedule 3)
    SELECT
        s.id, 'Blood Pressure Check',
        'Measure and record blood pressure readings with healthcare provider',
        'completed'::task_status_enum,
        '2024-01-15 14:10:00+00'::timestamptz, NULL::timestamptz,
        'BP: 118/78 - within normal range. Slightly improved from last month.',
        '2024-01-15 14:00:00+00'::timestamptz, '2024-01-15 14:10:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 2)

    UNION ALL

    SELECT
        s.id, 'Blood Work Analysis',
        'Complete comprehensive blood panel including cholesterol, glucose, and vitamin levels',
        'completed'::task_status_enum,
        '2024-01-15 14:20:00+00'::timestamptz, NULL::timestamptz,
        'All levels normal. Vitamin D slightly low - doctor recommends supplements.',
        '2024-01-15 14:10:00+00'::timestamptz, '2024-01-15 14:20:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 2)

    UNION ALL

    SELECT
        s.id, 'Physical Examination',
        'General physical examination including heart, lungs, reflexes, and mobility check',
        'in_progress'::task_status_enum,
        NULL, NULL::timestamptz,
        'Heart sounds good, lung capacity excellent. Still checking reflexes.',
        '2024-01-15 14:20:00+00'::timestamptz, '2024-01-15 14:25:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 2)

    UNION ALL

    SELECT
        s.id, 'Health Goals Discussion',
        'Discuss health goals, lifestyle changes, and create action plan with doctor',
        'not_started'::task_status_enum,
        NULL, NULL::timestamptz,
        NULL,
        '2024-01-15 14:30:00+00'::timestamptz, '2024-01-15 14:30:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 2)

    UNION ALL

    -- Tasks for Weekend Yoga Session (Schedule 4)
    SELECT
        s.id, 'Breathing Exercises',
        'Begin with 10 minutes of deep breathing and mindfulness meditation',
        'completed'::task_status_enum,
        '2024-01-06 08:10:00+00'::timestamptz, NULL::timestamptz,
        'Felt very centered and calm. Ocean breeze was perfect today.',
        '2024-01-06 08:00:00+00'::timestamptz, '2024-01-06 08:10:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 3)

    UNION ALL

    SELECT
        s.id, 'Sun Salutation Flow',
        'Complete 5 rounds of sun salutation sequence to warm up the body',
        'completed'::task_status_enum,
        '2024-01-06 08:25:00+00'::timestamptz, NULL::timestamptz,
        'Flow felt natural today. Balance was much better than last week.',
        '2024-01-06 08:10:00+00'::timestamptz, '2024-01-06 08:25:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 3)

    UNION ALL

    SELECT
        s.id, 'Standing Poses',
        'Practice warrior poses, tree pose, and triangle pose for strength and balance',
        'in_progress'::task_status_enum,
        NULL, NULL::timestamptz,
        'Working on tree pose - left side more stable than right side today.',
        '2024-01-06 08:25:00+00'::timestamptz, '2024-01-06 08:30:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 3)

    UNION ALL

    SELECT
        s.id, 'Relaxation & Savasana',
        'End with 15 minutes of relaxation poses and final savasana',
        'not_started'::task_status_enum,
        NULL, NULL::timestamptz,
        NULL,
        '2024-01-06 09:15:00+00'::timestamptz, '2024-01-06 09:15:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 3)

    UNION ALL

    -- Tasks for Photography Workshop (Schedule 5)
    SELECT
        s.id, 'Camera Setup & Settings',
        'Learn basic camera settings including aperture, shutter speed, and ISO fundamentals',
        'not_started'::task_status_enum,
        NULL, NULL::timestamptz,
        NULL,
        '2024-03-15 10:00:00+00'::timestamptz, '2024-03-15 10:00:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 4)

    UNION ALL

    SELECT
        s.id, 'Composition Techniques',
        'Practice rule of thirds, leading lines, and framing techniques',
        'not_started'::task_status_enum,
        NULL, NULL::timestamptz,
        NULL,
        '2024-03-15 11:00:00+00'::timestamptz, '2024-03-15 11:00:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 4)

    UNION ALL

    SELECT
        s.id, 'Lighting Workshop',
        'Understand natural light, golden hour, and artificial lighting setup',
        'not_started'::task_status_enum,
        NULL, NULL::timestamptz,
        NULL,
        '2024-03-15 13:00:00+00'::timestamptz, '2024-03-15 13:00:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 4)

    UNION ALL

    SELECT
        s.id, 'Post-Processing Basics',
        'Learn basic photo editing using Lightroom and Photoshop techniques',
        'not_started'::task_status_enum,
        NULL, NULL::timestamptz,
        NULL,
        '2024-03-15 14:30:00+00'::timestamptz, '2024-03-15 14:30:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 4)

    UNION ALL

    -- Tasks for Data Science Study Group (Schedule 6)
    SELECT
        s.id, 'Review Linear Regression',
        'Study and discuss linear regression concepts, assumptions, and implementation',
        'completed'::task_status_enum,
        '2024-01-10 18:45:00+00'::timestamptz, NULL::timestamptz,
        'Good discussion on overfitting. Need to practice more with regularization.',
        '2024-01-10 18:00:00+00'::timestamptz, '2024-01-10 18:45:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 5)

    UNION ALL

    SELECT
        s.id, 'Python Data Visualization',
        'Practice creating charts and graphs using matplotlib and seaborn libraries',
        'completed'::task_status_enum,
        '2024-01-10 19:30:00+00'::timestamptz, NULL::timestamptz,
        'Created beautiful scatter plots and heatmaps. Seaborn is much easier!',
        '2024-01-10 18:45:00+00'::timestamptz, '2024-01-10 19:30:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 5)

    UNION ALL

    SELECT
        s.id, 'Machine Learning Project',
        'Work on group project: predicting house prices using scikit-learn',
        'in_progress'::task_status_enum,
        NULL, NULL::timestamptz,
        'Feature engineering is tricky. Need to handle categorical variables better.',
        '2024-01-10 19:30:00+00'::timestamptz, '2024-01-10 19:45:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 5)

    UNION ALL

    SELECT
        s.id, 'Study Group Discussion',
        'Discuss challenges, share resources, and plan next session topics',
        'completed'::task_status_enum,
        '2024-01-10 20:00:00+00'::timestamptz, NULL::timestamptz,
        'Next session: deep learning fundamentals. Sarah will present on neural networks.',
        '2024-01-10 19:45:00+00'::timestamptz, '2024-01-10 20:00:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 5)

    UNION ALL

    -- Tasks for Morning Meditation (Schedule 7)
    SELECT
        s.id, 'Prepare Meditation Space',
        'Set up quiet space, comfortable cushion, and eliminate distractions',
        'completed'::task_status_enum,
        '2024-01-01 05:33:00+00'::timestamptz, NULL::timestamptz,
        'Used lavender essential oil today. Very calming atmosphere.',
        '2024-01-01 05:30:00+00'::timestamptz, '2024-01-01 05:33:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 6)

    UNION ALL

    SELECT
        s.id, 'Breathing Meditation',
        'Focus on breath awareness and mindful breathing for 15 minutes',
        'completed'::task_status_enum,
        '2024-01-01 05:48:00+00'::timestamptz, NULL::timestamptz,
        'Mind wandered a bit in the middle, but brought attention back to breath.',
        '2024-01-01 05:33:00+00'::timestamptz, '2024-01-01 05:48:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 6)

    UNION ALL

    SELECT
        s.id, 'Gratitude Practice',
        'Reflect on three things to be grateful for and set positive intention for the day',
        'completed'::task_status_enum,
        '2024-01-01 05:55:00+00'::timestamptz, NULL::timestamptz,
        'Grateful for health, family, and new opportunities. Feeling positive about today.',
        '2024-01-01 05:48:00+00'::timestamptz, '2024-01-01 05:55:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 6)

    UNION ALL

    SELECT
        s.id, 'Gentle Transition',
        'Slowly return to awareness and prepare for the day with gentle movements',
        'completed'::task_status_enum,
        '2024-01-01 06:00:00+00'::timestamptz, NULL::timestamptz,
        'Feel refreshed and centered. Ready to start the day mindfully.',
        '2024-01-01 05:55:00+00'::timestamptz, '2024-01-01 06:00:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 6)

    UNION ALL

    -- Tasks for Quarterly Business Review (Schedule 8)
    SELECT
        s.id, 'Prepare Financial Reports',
        'Compile Q1 financial reports including revenue, expenses, and profit analysis',
        'not_started'::task_status_enum,
        NULL, NULL::timestamptz,
        NULL,
        '2024-04-01 13:00:00+00'::timestamptz, '2024-04-01 13:00:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 7)

    UNION ALL

    SELECT
        s.id, 'Review KPIs & Metrics',
        'Analyze key performance indicators and business metrics from the quarter',
        'not_started'::task_status_enum,
        NULL, NULL::timestamptz,
        NULL,
        '2024-04-01 14:00:00+00'::timestamptz, '2024-04-01 14:00:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 7)

    UNION ALL

    SELECT
        s.id, 'Strategic Planning Session',
        'Discuss strategic initiatives and plan objectives for next quarter',
        'not_started'::task_status_enum,
        NULL, NULL::timestamptz,
        NULL,
        '2024-04-01 15:00:00+00'::timestamptz, '2024-04-01 15:00:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 7)

    UNION ALL

    SELECT
        s.id, 'Action Items & Follow-up',
        'Document action items, assign responsibilities, and schedule follow-up meetings',
        'not_started'::task_status_enum,
        NULL, NULL::timestamptz,
        NULL,
        '2024-04-01 16:00:00+00'::timestamptz, '2024-04-01 16:00:00+00'::timestamptz
    FROM new_schedule s WHERE s.id = (SELECT id FROM new_schedule LIMIT 1 OFFSET 7)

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
