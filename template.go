package main

const htmlTemplate = `<!DOCTYPE html>
<html lang="uk">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Графік відключень - Львів</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
            color: #333;
        }

        .container {
            max-width: 800px;
            margin: 0 auto;
        }

        header {
            background: white;
            padding: 30px;
            border-radius: 15px;
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
            margin-bottom: 30px;
            text-align: center;
        }

        h1 {
            color: #667eea;
            font-size: 2.5em;
            margin-bottom: 10px;
        }

        .subtitle {
            color: #666;
            font-size: 1.1em;
        }

        .group-selector {
            margin-top: 20px;
        }

        .group-selector label {
            display: block;
            color: #666;
            font-size: 0.9em;
            margin-bottom: 8px;
            font-weight: 600;
        }

        .group-selector select {
            width: 100%;
            padding: 12px 20px;
            font-size: 1.1em;
            border: 2px solid #667eea;
            border-radius: 10px;
            background: white;
            color: #333;
            cursor: pointer;
            transition: all 0.3s ease;
        }

        .group-selector select:hover {
            border-color: #764ba2;
        }

        .group-selector select:focus {
            outline: none;
            border-color: #764ba2;
            box-shadow: 0 0 0 3px rgba(118, 75, 162, 0.1);
        }

        .status-card {
            background: white;
            padding: 30px;
            border-radius: 15px;
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
            margin-bottom: 20px;
        }

        .status-header {
            display: flex;
            align-items: center;
            justify-content: space-between;
            margin-bottom: 20px;
            padding-bottom: 20px;
            border-bottom: 2px solid #f0f0f0;
        }

        .group-title {
            font-size: 2em;
            color: #667eea;
            font-weight: bold;
        }

        .power-status {
            display: flex;
            align-items: center;
            gap: 10px;
            font-size: 1.3em;
            font-weight: 600;
        }

        .power-status.on {
            color: #4caf50;
        }

        .power-status.off {
            color: #f44336;
        }

        .power-icon {
            font-size: 1.5em;
        }

        .next-outage {
            background: #fff3cd;
            border-left: 4px solid #ffc107;
            padding: 15px 20px;
            border-radius: 8px;
            margin-bottom: 20px;
        }

        .next-outage strong {
            color: #856404;
        }

        .schedule-list {
            list-style: none;
        }

        .date-item {
            border: 2px solid #e0e0e0;
            border-radius: 10px;
            padding: 20px;
            margin-bottom: 15px;
            transition: all 0.3s ease;
        }

        .date-item:hover {
            transform: translateY(-2px);
            box-shadow: 0 5px 15px rgba(0, 0, 0, 0.1);
        }

        .date-item.today {
            border-color: #667eea;
            background: linear-gradient(135deg, #f0f4ff 0%, #e8f0fe 100%);
        }

        .date-item.has-outages {
            border-color: #f44336;
            background: linear-gradient(135deg, #fff5f5 0%, #ffebee 100%);
        }

        .date-item.no-outages {
            border-color: #4caf50;
            background: linear-gradient(135deg, #f0fff1 0%, #e8f5e9 100%);
        }

        .date-header {
            display: flex;
            align-items: center;
            justify-content: space-between;
            margin-bottom: 12px;
        }

        .date-title {
            font-size: 1.3em;
            font-weight: 600;
            color: #333;
        }

        .today-badge {
            background: #667eea;
            color: white;
            padding: 4px 12px;
            border-radius: 20px;
            font-size: 0.8em;
            font-weight: 600;
        }

        .date-status {
            font-size: 1em;
            margin-bottom: 10px;
        }

        .date-status.power-on {
            color: #4caf50;
        }

        .date-status.power-off {
            color: #f44336;
        }

        .outages-list {
            list-style: none;
        }

        .outage-item {
            background: rgba(244, 67, 54, 0.1);
            padding: 10px 15px;
            border-radius: 8px;
            margin-bottom: 8px;
            display: flex;
            align-items: center;
            gap: 10px;
            font-weight: 500;
        }

        .time-badge {
            background: #f44336;
            color: white;
            padding: 3px 8px;
            border-radius: 5px;
            font-size: 0.9em;
            font-family: monospace;
        }

        .last-updated {
            margin-top: 15px;
            padding: 10px;
            background: #f5f5f5;
            border-radius: 6px;
            font-size: 0.85em;
            color: #666;
        }

        .api-info {
            background: white;
            padding: 20px;
            border-radius: 15px;
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
            margin-top: 20px;
        }

        .api-info h3 {
            color: #667eea;
            margin-bottom: 15px;
        }

        .api-endpoint {
            background: #f5f5f5;
            padding: 15px;
            border-radius: 8px;
            font-family: monospace;
            font-size: 0.95em;
            border-left: 4px solid #667eea;
            margin: 10px 0;
        }

        .api-description {
            color: #666;
            line-height: 1.6;
            margin-top: 10px;
        }

        footer {
            color: white;
            padding: 20px;
            font-size: 0.9em;
            display: flex;
            justify-content: space-between;
            align-items: center;
            gap: 20px;
        }

        .footer-left {
            text-align: left;
            flex: 1;
        }

        .footer-right {
            display: flex;
            align-items: center;
        }

        footer a {
            color: white;
            text-decoration: none;
            display: inline-flex;
            align-items: center;
            gap: 8px;
            padding: 8px 16px;
            background: rgba(255, 255, 255, 0.1);
            border-radius: 8px;
            transition: all 0.3s ease;
        }

        footer a:hover {
            background: rgba(255, 255, 255, 0.2);
            transform: translateY(-2px);
        }

        .github-icon {
            width: 20px;
            height: 20px;
        }

        .empty-state {
            text-align: center;
            padding: 60px 20px;
            color: #999;
        }

        .empty-state-icon {
            font-size: 4em;
            margin-bottom: 20px;
        }

        @media (max-width: 768px) {
            h1 {
                font-size: 1.8em;
            }

            .status-header {
                flex-direction: column;
                align-items: flex-start;
                gap: 15px;
            }

            .group-title {
                font-size: 1.5em;
            }

            footer {
                flex-direction: column;
                text-align: center;
                gap: 15px;
            }

            .footer-left {
                text-align: center;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>⚡ Графік відключень електроенергії</h1>
            <div class="subtitle">Львівська область</div>
            
            <div class="group-selector">
                <label for="groupSelect">Оберіть вашу групу:</label>
                <select id="groupSelect">
                    <option value="">-- Оберіть групу --</option>
                    {{range $key, $group := .Groups}}
                    <option value="{{$group.Name}}">Група {{$group.Name}}</option>
                    {{end}}
                </select>
            </div>
        </header>

        <div id="groupInfo" style="display: none;">
            <div class="status-card">
                <div class="status-header">
                    <div class="group-title" id="selectedGroupTitle"></div>
                    <div class="power-status" id="powerStatus">
                        <span class="power-icon"></span>
                        <span></span>
                    </div>
                </div>

                <div id="nextOutageInfo" style="display: none;" class="next-outage">
                    <strong>⏰ Наступне відключення:</strong> <span id="nextOutageTime"></span>
                </div>

                <ul class="schedule-list" id="scheduleList"></ul>
            </div>
        </div>

        <div id="emptyState" class="status-card">
            <div class="empty-state">
                <div class="empty-state-icon">📋</div>
                <p>Оберіть вашу групу зі списку вище, щоб переглянути графік відключень</p>
            </div>
        </div>

        <div class="api-info">
            <h3>🔌 API</h3>
            <p class="api-description">
                Для інтеграції з вашими ботами, розумними будинками і кавоварками доступний простенький API:
            </p>
            <div class="api-endpoint">
                GET /api/schedule
            </div>
            <p class="api-description">
                Повертає структуровані дані про графіки відключень у форматі JSON.
                CORS увімкнено для всіх доменів.
            </p>
        </div>

        <footer>
            <div class="footer-left">
                <p>Дані отримано з api.loe.lviv.ua</p>
                <p>Оновлення кожні 5 хвилин</p>
                {{if .FetchedAt}}
                <p style="font-size: 0.85em; opacity: 0.8;">Оновлено: {{formatTime .FetchedAt}}</p>
                {{end}}
            </div>
            <div class="footer-right">
                <a href="https://github.com/petroprotsakh/go-off-lviv" target="_blank" rel="noopener noreferrer">
                    <svg class="github-icon" viewBox="0 0 16 16" fill="currentColor">
                        <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.013 8.013 0 0016 8c0-4.42-3.58-8-8-8z"/>
                    </svg>
                    GitHub
                </a>
            </div>
        </footer>
    </div>

    <script>
        // Schedule data from server (passed as JSON)
        const scheduleData = JSON.parse('{{.GroupsJSON}}');
        
        // Get today's date in DD.MM.YYYY format
        const today = new Date().toLocaleDateString('uk-UA', {
            day: '2-digit',
            month: '2-digit',
            year: 'numeric'
        }).replace(/\//g, '.');

        // Elements
        const groupSelect = document.getElementById('groupSelect');
        const groupInfo = document.getElementById('groupInfo');
        const emptyState = document.getElementById('emptyState');
        const selectedGroupTitle = document.getElementById('selectedGroupTitle');
        const powerStatus = document.getElementById('powerStatus');
        const nextOutageInfo = document.getElementById('nextOutageInfo');
        const nextOutageTime = document.getElementById('nextOutageTime');
        const scheduleList = document.getElementById('scheduleList');

        // Check URL parameter for preselected group
        const urlParams = new URLSearchParams(window.location.search);
        const preselectedGroup = urlParams.get('group');
        if (preselectedGroup && scheduleData[preselectedGroup]) {
            groupSelect.value = preselectedGroup;
            showGroupSchedule(preselectedGroup);
        }

        // Handle group selection
        groupSelect.addEventListener('change', (e) => {
            const selectedGroup = e.target.value;
            if (selectedGroup) {
                // Update URL without page reload
                const url = new URL(window.location);
                url.searchParams.set('group', selectedGroup);
                window.history.pushState({}, '', url);
                
                showGroupSchedule(selectedGroup);
            } else {
                emptyState.style.display = 'block';
                groupInfo.style.display = 'none';
            }
        });

        function showGroupSchedule(groupNumber) {
            const group = scheduleData[groupNumber];
            if (!group) return;

            emptyState.style.display = 'none';
            groupInfo.style.display = 'block';

            // Set group title
            selectedGroupTitle.textContent = 'Група ' + group.name;

            // Set power status
            const powerIcon = powerStatus.querySelector('.power-icon');
            const powerText = powerStatus.querySelector('span:last-child');
            if (group.has_power) {
                powerStatus.className = 'power-status on';
                powerIcon.textContent = '✅';
                powerText.textContent = 'Світло Є';
            } else {
                powerStatus.className = 'power-status off';
                powerIcon.textContent = '⭕';
                powerText.textContent = 'Світла НЕМАЄ';
            }

            // Set next outage
            if (group.next_outage_at) {
                const nextDate = new Date(group.next_outage_at);
                const formattedDate = nextDate.toLocaleString('uk-UA', {
                    day: '2-digit',
                    month: '2-digit',
                    hour: '2-digit',
                    minute: '2-digit'
                });
                nextOutageInfo.style.display = 'block';
                nextOutageTime.textContent = formattedDate;
            } else {
                nextOutageInfo.style.display = 'none';
            }

            // Build schedule list
            scheduleList.innerHTML = '';
            
            if (!group.days || Object.keys(group.days).length === 0) {
                scheduleList.innerHTML = '<li class="date-item"><p style="text-align: center; color: #999;">Немає доступних даних про розклад</p></li>';
                return;
            }

            // Sort dates
            const sortedDates = Object.keys(group.days).sort((a, b) => {
                const [dayA, monthA, yearA] = a.split('.');
                const [dayB, monthB, yearB] = b.split('.');
                return new Date(yearA, monthA - 1, dayA) - new Date(yearB, monthB - 1, dayB);
            });

            sortedDates.forEach(date => {
                const dayInfo = group.days[date];
                const li = document.createElement('li');
                
                const isToday = date === today;
                const hasOutages = dayInfo.outages && dayInfo.outages.length > 0;
                
                li.className = 'date-item';
                if (isToday) li.classList.add('today');
                if (hasOutages) {
                    li.classList.add('has-outages');
                } else {
                    li.classList.add('no-outages');
                }

                let html = '<div class="date-header"><div class="date-title">📅 ' + date;
                if (isToday) html += ' <span class="today-badge">Сьогодні</span>';
                html += '</div></div>';

                if (hasOutages) {
                    html += '<div class="date-status power-off">⚠️ Заплановані відключення:</div>';
                    html += '<ul class="outages-list">';
                    dayInfo.outages.forEach(outage => {
                        html += '<li class="outage-item">';
                        html += '<span class="time-badge">' + outage.from + '</span>';
                        html += ' → ';
                        html += '<span class="time-badge">' + outage.to + '</span>';
                        html += '</li>';
                    });
                    html += '</ul>';
                } else {
                    html += '<div class="date-status power-on">✅ Світло є весь день</div>';
                }

                if (dayInfo.last_updated) {
                    const lastUpdated = new Date(dayInfo.last_updated);
                    const formattedUpdate = lastUpdated.toLocaleString('uk-UA', {
                        day: '2-digit',
                        month: '2-digit',
                        year: 'numeric',
                        hour: '2-digit',
                        minute: '2-digit'
                    });
                    html += '<div class="last-updated">Оновлено: ' + formattedUpdate + '</div>';
                }

                li.innerHTML = html;
                scheduleList.appendChild(li);
            });
        }

        // Auto-refresh every 5 minutes
        setTimeout(() => {
            location.reload();
        }, 5 * 60 * 1000);
    </script>
</body>
</html>`
