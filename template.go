package main

const htmlTemplate = `<!DOCTYPE html>
<html lang="uk">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Графік відключень електроенергії - Львів</title>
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
            max-width: 1200px;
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

        .last-update {
            margin-top: 15px;
            padding: 10px 20px;
            background: #f0f4ff;
            border-radius: 8px;
            display: inline-block;
            color: #555;
            font-size: 0.9em;
        }

        .schedule-section {
            background: white;
            padding: 30px;
            border-radius: 15px;
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
            margin-bottom: 30px;
        }

        .schedule-title {
            font-size: 2em;
            color: #667eea;
            margin-bottom: 15px;
            display: flex;
            align-items: center;
            gap: 10px;
        }

        .schedule-date {
            font-size: 1.2em;
            color: #666;
            margin-bottom: 10px;
        }

        .schedule-updated {
            font-size: 0.9em;
            color: #999;
            margin-bottom: 25px;
        }

        .groups-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
            gap: 20px;
        }

        .group-card {
            border: 2px solid #e0e0e0;
            border-radius: 10px;
            padding: 20px;
            transition: all 0.3s ease;
        }

        .group-card:hover {
            transform: translateY(-3px);
            box-shadow: 0 5px 15px rgba(0, 0, 0, 0.1);
        }

        .group-card.has-power {
            border-color: #4caf50;
            background: linear-gradient(135deg, #f0fff1 0%, #e8f5e9 100%);
        }

        .group-card.no-power {
            border-color: #f44336;
            background: linear-gradient(135deg, #fff5f5 0%, #ffebee 100%);
        }

        .group-header {
            display: flex;
            align-items: center;
            gap: 10px;
            margin-bottom: 15px;
        }

        .group-number {
            font-size: 1.8em;
            font-weight: bold;
            color: #667eea;
        }

        .status-badge {
            padding: 5px 15px;
            border-radius: 20px;
            font-size: 0.85em;
            font-weight: 600;
            text-transform: uppercase;
        }

        .status-badge.power-on {
            background: #4caf50;
            color: white;
        }

        .status-badge.power-off {
            background: #f44336;
            color: white;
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

        .no-schedule {
            text-align: center;
            padding: 40px;
            color: #999;
            font-size: 1.2em;
        }

        .api-info {
            background: white;
            padding: 20px;
            border-radius: 15px;
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
            margin-top: 30px;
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
            text-align: center;
            color: white;
            margin-top: 40px;
            padding: 20px;
            font-size: 0.9em;
        }

        @media (max-width: 768px) {
            h1 {
                font-size: 1.8em;
            }

            .schedule-title {
                font-size: 1.5em;
            }

            .groups-grid {
                grid-template-columns: 1fr;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>⚡ Графік відключень електроенергії</h1>
            <div class="subtitle">Львівська область</div>
            {{if .FetchedAt}}
            <div class="last-update">
                🕒 Оновлено: {{formatTime .FetchedAt}}
            </div>
            {{end}}
        </header>

        {{if .Today}}
        <div class="schedule-section">
            <div class="schedule-title">📅 Сьогодні</div>
            <div class="schedule-date">{{.Today.Date}}</div>
            {{if .Today.LastUpdated}}
            <div class="schedule-updated">Інформація станом на {{.Today.LastUpdated}}</div>
            {{end}}
            
            <div class="groups-grid">
                {{range .Today.Groups}}
                <div class="group-card {{if .HasPower}}has-power{{else}}no-power{{end}}">
                    <div class="group-header">
                        <div class="group-number">{{.Group}}</div>
                        <span class="status-badge {{if .HasPower}}power-on{{else}}power-off{{end}}">
                            {{if .HasPower}}Світло є{{else}}Відключення{{end}}
                        </span>
                    </div>
                    {{if not .HasPower}}
                        {{if .Outages}}
                        <ul class="outages-list">
                            {{range .Outages}}
                            <li class="outage-item">
                                <span class="time-badge">{{.From}}</span>
                                →
                                <span class="time-badge">{{.To}}</span>
                            </li>
                            {{end}}
                        </ul>
                        {{end}}
                    {{end}}
                </div>
                {{end}}
            </div>
        </div>
        {{end}}

        {{if .Tomorrow}}
        <div class="schedule-section">
            <div class="schedule-title">📅 Завтра</div>
            <div class="schedule-date">{{.Tomorrow.Date}}</div>
            {{if .Tomorrow.LastUpdated}}
            <div class="schedule-updated">Інформація станом на {{.Tomorrow.LastUpdated}}</div>
            {{end}}
            
            <div class="groups-grid">
                {{range .Tomorrow.Groups}}
                <div class="group-card {{if .HasPower}}has-power{{else}}no-power{{end}}">
                    <div class="group-header">
                        <div class="group-number">{{.Group}}</div>
                        <span class="status-badge {{if .HasPower}}power-on{{else}}power-off{{end}}">
                            {{if .HasPower}}Світло є{{else}}Відключення{{end}}
                        </span>
                    </div>
                    {{if not .HasPower}}
                        {{if .Outages}}
                        <ul class="outages-list">
                            {{range .Outages}}
                            <li class="outage-item">
                                <span class="time-badge">{{.From}}</span>
                                →
                                <span class="time-badge">{{.To}}</span>
                            </li>
                            {{end}}
                        </ul>
                        {{end}}
                    {{end}}
                </div>
                {{end}}
            </div>
        </div>
        {{end}}

        {{if and (not .Today) (not .Tomorrow)}}
        <div class="schedule-section">
            <div class="no-schedule">
                Розклад наразі недоступний. Будь ласка, спробуйте пізніше.
            </div>
        </div>
        {{end}}

        <div class="api-info">
            <h3>🔌 API</h3>
            <p class="api-description">
                Для інтеграції з вашими ботами, розумними будинками і кавоварками доступний простенький API:
            </p>
            <div class="api-endpoint">
                GET /api/schedule
            </div>
            <p class="api-description">
                Повертає структуровані дані про графіки відключень на сьогодні та завтра у форматі JSON.
                CORS увімкнено для всіх доменів.
            </p>
        </div>

        <footer>
            <p>Дані отримано з api.loe.lviv.ua</p>
            <p>Оновлення кожні 5 хвилин</p>
        </footer>
    </div>

    <script>
        // Auto-refresh every 5 minutes
        setTimeout(() => {
            location.reload();
        }, 5 * 60 * 1000);
    </script>
</body>
</html>`
