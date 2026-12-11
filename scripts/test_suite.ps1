# ==============================================================================
# RecruitPro Automated Test Suite
# Tests: Database logic, Auth, RBAC, Candidate, Recruiter, Employer, Admin flows
# ==============================================================================

$baseUrl = "http://localhost:8080"
$totalTests = 0
$passedTests = 0
$failedTests = 0

function Report-Assert($scenario, $expected, $actual, $condition) {
    $script:totalTests++
    if ($condition) {
        $script:passedTests++
        Write-Host "  [PASS] $scenario" -ForegroundColor Green
    } else {
        $script:failedTests++
        Write-Host "  [FAIL] $scenario" -ForegroundColor Red
        Write-Host "         Expected: $expected" -ForegroundColor DarkGray
        Write-Host "         Actual:   $actual" -ForegroundColor DarkGray
    }
}

function Run-Curl($argsList) {
    $pinfo = New-Object System.Diagnostics.ProcessStartInfo
    $pinfo.FileName = "curl.exe"
    $pinfo.Arguments = $argsList
    $pinfo.RedirectStandardOutput = $true
    $pinfo.RedirectStandardError = $true
    $pinfo.UseShellExecute = $false
    $pinfo.CreateNoWindow = $true

    $p = New-Object System.Diagnostics.Process
    $p.StartInfo = $pinfo
    $p.Start() | Out-Null
    $stdout = $p.StandardOutput.ReadToEnd()
    $stderr = $p.StandardError.ReadToEnd()
    $p.WaitForExit()
    return @{ ExitCode = $p.ExitCode; Stdout = $stdout; Stderr = $stderr }
}

Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host "   RECRUITPRO 95 — AUTOMATED TEST SUITE RUNNER           " -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan

# ─── SECTION 1: DATABASE LOGIC & STORED OBJECTS ─────────────────
Write-Host "`n[1/6] Testing Database Logic & Constraints..." -ForegroundColor Yellow

# Test 1.1: calculate_match_score
$score = docker exec recruitment-agency-db-1 psql -U app -d recruitment -t -A -c "SELECT calculate_match_score(1, 1);"
Report-Assert "Function calculate_match_score(1, 1) returns valid score" "100.00" $score.Trim() ($score.Trim() -eq "100.00")

# Test 1.2: vw_vacancy_pipeline view
$viewCount = docker exec recruitment-agency-db-1 psql -U app -d recruitment -t -A -c "SELECT COUNT(*) FROM vw_vacancy_pipeline;"
Report-Assert "View vw_vacancy_pipeline exists and returns rows" ">0" $viewCount.Trim() ([int]$viewCount.Trim() -gt 0)

# Test 1.3: vw_recruiter_kpi view
$kpiCount = docker exec recruitment-agency-db-1 psql -U app -d recruitment -t -A -c "SELECT COUNT(*) FROM vw_recruiter_kpi;"
Report-Assert "View vw_recruiter_kpi exists and returns rows" ">0" $kpiCount.Trim() ([int]$kpiCount.Trim() -gt 0)

# Test 1.4: trg_check_interview_conflict (prevent double booking)
$conflictTest = docker exec recruitment-agency-db-1 psql -U app -d recruitment -c "INSERT INTO interviews (application_id, scheduled_at, duration_min, format, link_or_addr, created_by) VALUES (2, '2026-11-12 11:30:00+03', 60, 'online', 'https://test', 1);" 2>&1
$hasConflictErr = $conflictTest -match "Конфликт: у рекрутера уже назначено собеседование"
Report-Assert "Trigger trg_check_interview_conflict prevents recruiter double booking" "Error raised" $hasConflictErr $hasConflictErr

# Test 1.5: trg_on_candidate_hired (auto-close vacancy + auto-reject others)
$hireTest = docker exec recruitment-agency-db-1 psql -U app -d recruitment -t -A -c "BEGIN; INSERT INTO vacancies (id, employer_id, title, status) VALUES (999, 1, 'Temp', 'open'); INSERT INTO applications (id, vacancy_id, candidate_id, stage) VALUES (998, 999, 1, 'interview'), (999, 999, 2, 'screening'); UPDATE applications SET stage = 'hired' WHERE id = 998; SELECT status FROM vacancies WHERE id = 999; ROLLBACK;"
Report-Assert "Trigger trg_on_candidate_hired auto-closes vacancy upon hire" "closed" $hireTest.Trim().Split("`n")[-1].Trim() ($hireTest -match "closed")

# ─── SECTION 2: AUTH & SESSION MANAGEMENT ───────────────────────
Write-Host "`n[2/6] Testing Authentication & Session Management..." -ForegroundColor Yellow

$cookieJar = "$env:TEMP\recruit_test_cookies.txt"
Remove-Item $cookieJar -ErrorAction SilentlyContinue

# Test 2.1: Anonymous access to /admin redirects to /login
$res = Run-Curl "-s -w `"%{http_code}`" $baseUrl/admin -o NUL"
Report-Assert "Anonymous access to /admin redirects to /login" "303" $res.Stdout ($res.Stdout -eq "303")

# Test 2.2: Login with invalid password fails
$res = Run-Curl "-s -w `"%{http_code}`" -d `"email=admin@agency.ru&password=wrongpassword`" $baseUrl/login -o $env:TEMP\login_err.html"
$body = Get-Content -Raw "$env:TEMP\login_err.html" -ErrorAction SilentlyContinue
$hasErr = $body -match "Неверный email или пароль"
Report-Assert "Login with invalid password rejected with error" "Contains error" $hasErr $hasErr

# Test 2.3: Login as Candidate (ivan@mail.ru)
Remove-Item $cookieJar -ErrorAction SilentlyContinue
$res = Run-Curl "-s -c `"$cookieJar`" -w `"%{http_code}`" -d `"email=ivan@mail.ru&password=password123`" $baseUrl/login -o NUL"
Report-Assert "Login as Candidate (ivan@mail.ru) returns 303 Redirect" "303" $res.Stdout ($res.Stdout -eq "303")

# Test 2.4: Candidate Dashboard access
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/candidate/dashboard -o $env:TEMP\cand_dash.html"
$dashContent = Get-Content -Raw "$env:TEMP\cand_dash.html" -ErrorAction SilentlyContinue
$dashOk = ($res.Stdout -eq "200") -and ($dashContent -match "CANDIDATE_WORKSTATION|Иван")
Report-Assert "Candidate Dashboard loads with 200 OK and user data" "200 OK + data" "$($res.Stdout)" $dashOk

# Test 2.5: Logout clears session
$res = Run-Curl "-s -b `"$cookieJar`" -c `"$cookieJar`" -w `"%{http_code}`" -X POST $baseUrl/logout -o NUL"
$afterLogout = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/candidate/dashboard -o NUL"
Report-Assert "POST /logout clears session and subsequent requests redirect" "303" $afterLogout.Stdout ($afterLogout.Stdout -eq "303")

# ─── SECTION 3: ROLE-BASED ACCESS CONTROL (RBAC) ─────────────────
Write-Host "`n[3/6] Testing RBAC & Role Isolation..." -ForegroundColor Yellow

# Login again as Candidate
Remove-Item $cookieJar -ErrorAction SilentlyContinue
Run-Curl "-s -c `"$cookieJar`" -d `"email=ivan@mail.ru&password=password123`" $baseUrl/login -o NUL" | Out-Null

# Test 3.1: Candidate cannot access /admin (403 Forbidden)
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/admin -o NUL"
Report-Assert "Candidate accessing /admin is blocked with 403 Forbidden" "403" $res.Stdout ($res.Stdout -eq "403")

# Test 3.2: Candidate cannot access /recruiter/dashboard (403 Forbidden)
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/recruiter/dashboard -o NUL"
Report-Assert "Candidate accessing /recruiter/dashboard is blocked with 403 Forbidden" "403" $res.Stdout ($res.Stdout -eq "403")

# Test 3.3: Candidate cannot access /employer/dashboard (403 Forbidden)
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/employer/dashboard -o NUL"
Report-Assert "Candidate accessing /employer/dashboard is blocked with 403 Forbidden" "403" $res.Stdout ($res.Stdout -eq "403")

# ─── SECTION 4: CANDIDATE SCENARIOS ──────────────────────────────
Write-Host "`n[4/6] Testing Candidate Endpoints & Workflows..." -ForegroundColor Yellow

# Test 4.1: Profile Page
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/candidate/profile -o NUL"
Report-Assert "GET /candidate/profile returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 4.2: Update Profile
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" -d `"first_name=Иван&last_name=Иванов&phone=+7-901-111-11-11&telegram=ivan_go&location=Москва&desired_salary=160000&status=active`" $baseUrl/candidate/profile -o NUL"
Report-Assert "POST /candidate/profile updates profile and redirects" "303" $res.Stdout ($res.Stdout -eq "303")

# Test 4.3: Skills Page
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/candidate/skills -o NUL"
Report-Assert "GET /candidate/skills returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 4.4: Add Skill
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" -d `"skill_id=14&level=mid`" $baseUrl/candidate/skills/add -o NUL"
Report-Assert "POST /candidate/skills/add adds skill and redirects" "303" $res.Stdout ($res.Stdout -eq "303")

# Test 4.5: Resumes Page
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/candidate/resumes -o NUL"
Report-Assert "GET /candidate/resumes returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 4.6: Vacancies Page (Match score calculation)
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/candidate/vacancies -o $env:TEMP\cand_vacs.html"
$vacsBody = Get-Content -Raw "$env:TEMP\cand_vacs.html" -ErrorAction SilentlyContinue
$hasMatchScore = $vacsBody -match "MATCH|совпадение|%"
Report-Assert "GET /candidate/vacancies lists vacancies with Match Score %" "200 OK + match score" "$($res.Stdout)" (($res.Stdout -eq "200") -and $hasMatchScore)

# Test 4.7: Vacancy Detail Page
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/candidate/vacancies/1 -o NUL"
Report-Assert "GET /candidate/vacancies/1 returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 4.8: Applications Page
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/candidate/applications -o NUL"
Report-Assert "GET /candidate/applications returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 4.9: Download Resume
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/resumes/download/1 -o $env:TEMP\downloaded_cv.pdf"
$fileSize = (Get-Item "$env:TEMP\downloaded_cv.pdf" -ErrorAction SilentlyContinue).Length
Report-Assert "GET /resumes/download/1 downloads resume binary" "200 OK & size > 0" "$($res.Stdout) ($fileSize bytes)" (($res.Stdout -eq "200") -and ($fileSize -gt 0))

# ─── SECTION 5: RECRUITER & EMPLOYER SCENARIOS ──────────────────
Write-Host "`n[5/6] Testing Recruiter & Employer Scenarios..." -ForegroundColor Yellow

# Login as Recruiter
Remove-Item $cookieJar -ErrorAction SilentlyContinue
Run-Curl "-s -c `"$cookieJar`" -d `"email=recruiter1@agency.ru&password=password123`" $baseUrl/login -o NUL" | Out-Null

# Test 5.1: Recruiter Dashboard
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/recruiter/dashboard -o NUL"
Report-Assert "GET /recruiter/dashboard returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 5.2: Recruiter Vacancies list
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/recruiter/vacancies -o NUL"
Report-Assert "GET /recruiter/vacancies returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 5.3: Recruiter Kanban Pipeline
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/recruiter/vacancies/2/pipeline -o $env:TEMP\rec_pipe.html"
$pipeBody = Get-Content -Raw "$env:TEMP\rec_pipe.html" -ErrorAction SilentlyContinue
$pipeOk = ($res.Stdout -eq "200") -and ($pipeBody -match "Канбан|col-screening|col-interview")
Report-Assert "GET /recruiter/vacancies/2/pipeline renders Kanban board" "200 OK + Kanban columns" "$($res.Stdout)" $pipeOk

# Test 5.4: Recruiter Advance Stage
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" -d `"stage=screening&comment=Тестовый перевод`" $baseUrl/recruiter/applications/2/advance -o NUL"
Report-Assert "POST /recruiter/applications/2/advance advances stage" "303" $res.Stdout ($res.Stdout -eq "303")

# Test 5.5: Recruiter Update Note
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" -d `"note=Обновлённая заметка по кандидату`" $baseUrl/recruiter/applications/2/note -o NUL"
Report-Assert "POST /recruiter/applications/2/note saves note" "303" $res.Stdout ($res.Stdout -eq "303")

# Test 5.6: Recruiter Interviews Page
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/recruiter/interviews -o NUL"
Report-Assert "GET /recruiter/interviews returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 5.7: Recruiter Resumes Database
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/recruiter/resumes -o NUL"
Report-Assert "GET /recruiter/resumes returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Login as Employer
Remove-Item $cookieJar -ErrorAction SilentlyContinue
Run-Curl "-s -c `"$cookieJar`" -d `"email=hr@techcorp.ru&password=password123`" $baseUrl/login -o NUL" | Out-Null

# Test 5.8: Employer Dashboard
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/employer/dashboard -o NUL"
Report-Assert "GET /employer/dashboard returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 5.9: Employer Vacancies
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/employer/vacancies -o NUL"
Report-Assert "GET /employer/vacancies returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 5.10: Employer Vacancy Candidates
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/employer/vacancies/2/candidates -o NUL"
Report-Assert "GET /employer/vacancies/2/candidates returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# ─── SECTION 6: ADMIN SCENARIOS ─────────────────────────────────
Write-Host "`n[6/6] Testing Administrator Endpoints & Controls..." -ForegroundColor Yellow

# Login as Admin
Remove-Item $cookieJar -ErrorAction SilentlyContinue
Run-Curl "-s -c `"$cookieJar`" -d `"email=admin@agency.ru&password=password123`" $baseUrl/login -o NUL" | Out-Null

# Test 6.1: Admin Dashboard
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/admin -o NUL"
Report-Assert "GET /admin returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 6.2: Admin Users management
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/admin/users -o NUL"
Report-Assert "GET /admin/users returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 6.3: Admin Vacancies
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/admin/vacancies -o NUL"
Report-Assert "GET /admin/vacancies returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 6.4: Admin Resumes
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/admin/resumes -o NUL"
Report-Assert "GET /admin/resumes returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 6.5: Admin Skills Dictionary
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/admin/skills -o NUL"
Report-Assert "GET /admin/skills returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 6.6: Admin Specialties Dictionary
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/admin/specialties -o NUL"
Report-Assert "GET /admin/specialties returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 6.7: Admin Analytics Page (KPIs, funnels)
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/admin/analytics -o NUL"
Report-Assert "GET /admin/analytics returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 6.8: Admin Audit Log
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/admin/audit-log -o NUL"
Report-Assert "GET /admin/audit-log returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# Test 6.9: Admin Applications List
$res = Run-Curl "-s -b `"$cookieJar`" -w `"%{http_code}`" $baseUrl/admin/applications -o NUL"
Report-Assert "GET /admin/applications returns 200 OK" "200" $res.Stdout ($res.Stdout -eq "200")

# ─── SUMMARY ────────────────────────────────────────────────────
Write-Host "`n==========================================================" -ForegroundColor Cyan
Write-Host "                  TEST EXECUTION SUMMARY                  " -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host " Total Scenarios Tested: $totalTests"
Write-Host " Passed:                 $passedTests" -ForegroundColor Green
Write-Host " Failed:                 $failedTests" -ForegroundColor $(if ($failedTests -eq 0) { "Green" } else { "Red" })

Remove-Item $cookieJar -ErrorAction SilentlyContinue
exit $failedTests
