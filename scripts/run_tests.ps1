$ErrorActionPreference = "Continue"

$baseUrl = "http://localhost:8080"
$totalTests = 0
$passedTests = 0
$failedTests = 0

function Assert-Test {
    param(
        [string]$Name,
        [string]$Expected,
        [string]$Actual,
        [bool]$Pass
    )
    $script:totalTests++
    if ($Pass) {
        $script:passedTests++
        Write-Host "  [PASS] $Name" -ForegroundColor Green
    } else {
        $script:failedTests++
        Write-Host "  [FAIL] $Name" -ForegroundColor Red
        Write-Host "         Expected: $Expected" -ForegroundColor DarkGray
        Write-Host "         Actual:   $Actual" -ForegroundColor DarkGray
    }
}

Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host "   RECRUITPRO 95 -- COMPREHENSIVE TEST SUITE RUNNER       " -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan

# -------------------------------------------------------------
# 1. DATABASE OBJECTS & PROCEDURES
# -------------------------------------------------------------
Write-Host "`n[1/6] Database Logic & Procedures..." -ForegroundColor Yellow

$score = ((docker exec recruitment-agency-db-1 psql -U app -d recruitment -t -A -c "SELECT calculate_match_score(1, 1);") | Out-String).Trim()
Assert-Test -Name "calculate_match_score(1, 1)" -Expected "100.00" -Actual $score -Pass ($score -eq "100.00")

$pipeCount = [int](((docker exec recruitment-agency-db-1 psql -U app -d recruitment -t -A -c "SELECT COUNT(*) FROM vw_vacancy_pipeline;") | Out-String).Trim())
Assert-Test -Name "View vw_vacancy_pipeline" -Expected ">0" -Actual "$pipeCount" -Pass ($pipeCount -gt 0)

$kpiCount = [int](((docker exec recruitment-agency-db-1 psql -U app -d recruitment -t -A -c "SELECT COUNT(*) FROM vw_recruiter_kpi;") | Out-String).Trim())
Assert-Test -Name "View vw_recruiter_kpi" -Expected ">0" -Actual "$kpiCount" -Pass ($kpiCount -gt 0)

$conflictSql = "INSERT INTO interviews (application_id, scheduled_at, duration_min, format, link_or_addr, created_by) VALUES (2, '2026-11-12 11:30:00+03', 60, 'online', 'https://test', 1);"
$conflictOut = (docker exec recruitment-agency-db-1 psql -U app -d recruitment -c $conflictSql 2>&1) | Out-String
$hasConflict = [bool]($conflictOut -match "Конфликт")
Assert-Test -Name "Trigger trg_check_interview_conflict" -Expected "Conflict error" -Actual "Raised" -Pass $hasConflict

$hireSql = "BEGIN; INSERT INTO vacancies (id, employer_id, title, status) VALUES (999, 1, 'Temp', 'open'); INSERT INTO applications (id, vacancy_id, candidate_id, stage) VALUES (998, 999, 1, 'interview'), (999, 999, 2, 'screening'); UPDATE applications SET stage = 'hired' WHERE id = 998; SELECT status FROM vacancies WHERE id = 999; ROLLBACK;"
$hireOut = (docker exec recruitment-agency-db-1 psql -U app -d recruitment -t -A -c $hireSql) | Out-String
$isClosed = [bool]($hireOut -match "closed")
Assert-Test -Name "Trigger trg_on_candidate_hired auto-close" -Expected "closed" -Actual "closed" -Pass $isClosed

$closeProcSql = "BEGIN; INSERT INTO vacancies (id, employer_id, title, status) VALUES (999, 1, 'Temp', 'open'); INSERT INTO applications (id, vacancy_id, candidate_id, stage) VALUES (998, 999, 1, 'interview'); CALL close_vacancy(999, 1, 'Test close'); SELECT status FROM vacancies WHERE id = 999; SELECT stage, rejection_reason FROM applications WHERE id = 998; ROLLBACK;"
$closeProcOut = (docker exec recruitment-agency-db-1 psql -U app -d recruitment -t -A -c $closeProcSql) | Out-String
$procOk = [bool]($closeProcOut -match "closed" -and $closeProcOut -match "rejected")
Assert-Test -Name "Procedure close_vacancy(id, user_id, reason)" -Expected "closed and rejected" -Actual "closed" -Pass $procOk

# -------------------------------------------------------------
# 2. AUTHENTICATION & SESSIONS
# -------------------------------------------------------------
Write-Host "`n[2/6] Authentication & Session Management..." -ForegroundColor Yellow

$anonCode = ((curl.exe -s -w "%{http_code}" "$baseUrl/admin" -o NUL) | Out-String).Trim()
Assert-Test -Name "Anonymous access to /admin redirected to /login" -Expected "303" -Actual $anonCode -Pass ($anonCode -eq "303")

$cookieJar = "$env:TEMP\suite_cookie.txt"
Remove-Item $cookieJar -ErrorAction SilentlyContinue

$badLogin = (curl.exe -s -d "email=admin@agency.ru&password=wrong" "$baseUrl/login") | Out-String
$hasLoginErr = [bool]($badLogin -match "Неверный email или пароль")
Assert-Test -Name "Login with invalid credentials rejected" -Expected "Contains error" -Actual "Has error" -Pass $hasLoginErr

$candLogin = ((curl.exe -s -c $cookieJar -w "%{http_code}" -d "email=ivan@mail.ru&password=password123" "$baseUrl/login" -o NUL) | Out-String).Trim()
Assert-Test -Name "Login as Candidate (ivan@mail.ru)" -Expected "303" -Actual $candLogin -Pass ($candLogin -eq "303")

$candDash = (curl.exe -s -b $cookieJar "$baseUrl/candidate/dashboard") | Out-String
$candDashOk = [bool]($candDash -match "Иван" -and $candDash -match "CANDIDATE_DESKTOP")
Assert-Test -Name "Candidate Dashboard displays user profile" -Expected "Contains user info" -Actual "Rendered OK" -Pass $candDashOk

# -------------------------------------------------------------
# 3. RBAC & DATA ISOLATION
# -------------------------------------------------------------
Write-Host "`n[3/6] Role-Based Access Control (RBAC)..." -ForegroundColor Yellow

$candToAdmin = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/admin" -o NUL) | Out-String).Trim()
Assert-Test -Name "Candidate cannot access /admin (403)" -Expected "403" -Actual $candToAdmin -Pass ($candToAdmin -eq "403")

$candToRec = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/recruiter/dashboard" -o NUL) | Out-String).Trim()
Assert-Test -Name "Candidate cannot access /recruiter/dashboard (403)" -Expected "403" -Actual $candToRec -Pass ($candToRec -eq "403")

$candToEmp = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/employer/dashboard" -o NUL) | Out-String).Trim()
Assert-Test -Name "Candidate cannot access /employer/dashboard (403)" -Expected "403" -Actual $candToEmp -Pass ($candToEmp -eq "403")

# -------------------------------------------------------------
# 4. CANDIDATE WORKFLOWS
# -------------------------------------------------------------
Write-Host "`n[4/6] Candidate Workflows..." -ForegroundColor Yellow

$profCode = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/candidate/profile" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /candidate/profile" -Expected "200" -Actual $profCode -Pass ($profCode -eq "200")

$updateProf = ((curl.exe -s -b $cookieJar -w "%{http_code}" -d "first_name=Иван&last_name=Иванов&phone=+7-901-111-11-11&telegram=ivan_go&location=Москва&desired_salary=160000&status=active" "$baseUrl/candidate/profile" -o NUL) | Out-String).Trim()
Assert-Test -Name "POST /candidate/profile" -Expected "303" -Actual $updateProf -Pass ($updateProf -eq "303")

$skillsCode = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/candidate/skills" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /candidate/skills" -Expected "200" -Actual $skillsCode -Pass ($skillsCode -eq "200")

$resumesCode = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/candidate/resumes" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /candidate/resumes" -Expected "200" -Actual $resumesCode -Pass ($resumesCode -eq "200")

$vacsHtml = (curl.exe -s -b $cookieJar "$baseUrl/candidate/vacancies") | Out-String
$hasMatch = [bool]($vacsHtml -match "MATCH|совпадение|%")
Assert-Test -Name "GET /candidate/vacancies with Match Score" -Expected "Contains Match Score" -Actual "Found" -Pass $hasMatch

$vacDetail = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/candidate/vacancies/1" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /candidate/vacancies/1" -Expected "200" -Actual $vacDetail -Pass ($vacDetail -eq "200")

$appsCode = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/candidate/applications" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /candidate/applications" -Expected "200" -Actual $appsCode -Pass ($appsCode -eq "200")

$dlFile = "$env:TEMP\candidate_cv.pdf"
Remove-Item $dlFile -ErrorAction SilentlyContinue
$dlCode = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/resumes/download/1" -o $dlFile) | Out-String).Trim()
$dlLen = if (Test-Path $dlFile) { (Get-Item $dlFile).Length } else { 0 }
Assert-Test -Name "GET /resumes/download/1" -Expected "200 & bytes>0" -Actual "$dlCode ($dlLen bytes)" -Pass ($dlCode -eq "200" -and $dlLen -gt 0)

# -------------------------------------------------------------
# 5. RECRUITER & EMPLOYER WORKFLOWS
# -------------------------------------------------------------
Write-Host "`n[5/6] Recruiter & Employer Workflows..." -ForegroundColor Yellow

Remove-Item $cookieJar -ErrorAction SilentlyContinue
curl.exe -s -c $cookieJar -d "email=recruiter1@agency.ru&password=password123" "$baseUrl/login" -o NUL | Out-Null

$recDash = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/recruiter/dashboard" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /recruiter/dashboard" -Expected "200" -Actual $recDash -Pass ($recDash -eq "200")

$recVacs = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/recruiter/vacancies" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /recruiter/vacancies" -Expected "200" -Actual $recVacs -Pass ($recVacs -eq "200")

$pipeHtml = (curl.exe -s -b $cookieJar "$baseUrl/recruiter/vacancies/2/pipeline") | Out-String
$pipeHasCols = [bool]($pipeHtml -match "col-screening" -and $pipeHtml -match "col-interview")
Assert-Test -Name "GET /recruiter/vacancies/2/pipeline (Kanban)" -Expected "Kanban Columns" -Actual "Rendered" -Pass $pipeHasCols

$noteCode = ((curl.exe -s -b $cookieJar -w "%{http_code}" -d "note=Собеседование согласовано" "$baseUrl/recruiter/applications/1/note" -o NUL) | Out-String).Trim()
Assert-Test -Name "POST /recruiter/applications/1/note" -Expected "303" -Actual $noteCode -Pass ($noteCode -eq "303")

$interviewsCode = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/recruiter/interviews" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /recruiter/interviews" -Expected "200" -Actual $interviewsCode -Pass ($interviewsCode -eq "200")

$resumesDb = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/recruiter/resumes" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /recruiter/resumes" -Expected "200" -Actual $resumesDb -Pass ($resumesDb -eq "200")

Remove-Item $cookieJar -ErrorAction SilentlyContinue
curl.exe -s -c $cookieJar -d "email=hr@techcorp.ru&password=password123" "$baseUrl/login" -o NUL | Out-Null

$empDash = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/employer/dashboard" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /employer/dashboard" -Expected "200" -Actual $empDash -Pass ($empDash -eq "200")

$empVacs = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/employer/vacancies" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /employer/vacancies" -Expected "200" -Actual $empVacs -Pass ($empVacs -eq "200")

$empCands = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/employer/vacancies/2/candidates" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /employer/vacancies/2/candidates" -Expected "200" -Actual $empCands -Pass ($empCands -eq "200")

# -------------------------------------------------------------
# 6. ADMINISTRATOR WORKFLOWS
# -------------------------------------------------------------
Write-Host "`n[6/6] Administrator Controls & System Integrity..." -ForegroundColor Yellow

Remove-Item $cookieJar -ErrorAction SilentlyContinue
curl.exe -s -c $cookieJar -d "email=admin@agency.ru&password=password123" "$baseUrl/login" -o NUL | Out-Null

$adminDash = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/admin" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /admin" -Expected "200" -Actual $adminDash -Pass ($adminDash -eq "200")

$adminUsers = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/admin/users" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /admin/users" -Expected "200" -Actual $adminUsers -Pass ($adminUsers -eq "200")

$adminVacs = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/admin/vacancies" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /admin/vacancies" -Expected "200" -Actual $adminVacs -Pass ($adminVacs -eq "200")

$adminRes = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/admin/resumes" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /admin/resumes" -Expected "200" -Actual $adminRes -Pass ($adminRes -eq "200")

$adminSkills = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/admin/skills" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /admin/skills" -Expected "200" -Actual $adminSkills -Pass ($adminSkills -eq "200")

$adminSpecs = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/admin/specialties" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /admin/specialties" -Expected "200" -Actual $adminSpecs -Pass ($adminSpecs -eq "200")

$adminAnalytics = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/admin/analytics" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /admin/analytics" -Expected "200" -Actual $adminAnalytics -Pass ($adminAnalytics -eq "200")

$adminAudit = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/admin/audit-log" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /admin/audit-log" -Expected "200" -Actual $adminAudit -Pass ($adminAudit -eq "200")

$adminApps = ((curl.exe -s -b $cookieJar -w "%{http_code}" "$baseUrl/admin/applications" -o NUL) | Out-String).Trim()
Assert-Test -Name "GET /admin/applications" -Expected "200" -Actual $adminApps -Pass ($adminApps -eq "200")

# -------------------------------------------------------------
# SUMMARY
# -------------------------------------------------------------
Write-Host "`n==========================================================" -ForegroundColor Cyan
Write-Host "                  TEST EXECUTION SUMMARY                  " -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host " Total Scenarios Tested: $totalTests"
Write-Host " Passed:                 $passedTests" -ForegroundColor Green
Write-Host " Failed:                 $failedTests" -ForegroundColor $(if ($failedTests -eq 0) { "Green" } else { "Red" })

Remove-Item $cookieJar -ErrorAction SilentlyContinue
if ($failedTests -gt 0) { exit 1 } else { exit 0 }
