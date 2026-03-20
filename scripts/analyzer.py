#!/usr/bin/env python3
import sys
import json
from datetime import datetime, timezone
from typing import List, Dict, Any

# ANSI Color Codes
class Colors:
    RESET = "\033[0m"
    BOLD = "\033[1m"
    GREEN = "\033[92m"
    YELLOW = "\033[93m"
    RED = "\033[91m"
    GRAY = "\033[90m"

def log_error(message: str):
    """Пишет ошибки в stderr"""
    print(f"{Colors.RED}[ERROR]{Colors.RESET} {message}", file=sys.stderr)

def parse_iso_date(date_string: str) -> datetime:
    """Парсит ISO 8601 дату от GitHub"""
    # GitHub возвращает дату с 'Z' на конце, что означает UTC
    if date_string.endswith('Z'):
        date_string = date_string[:-1] + '+00:00'
    return datetime.fromisoformat(date_string)

def analyze_repo(repo: Dict[str, Any], now: datetime) -> str:
    """Возвращает цветной статус репозитория"""
    if not repo.get('success'):
        return f"{Colors.RED}Ошибка API{Colors.RESET}"

    try:
        last_push = parse_iso_date(repo['last_pushed_at'])
        # Делаем даты сопоставимыми (обе UTC)
        if last_push.tzinfo is None:
            last_push = last_push.replace(tzinfo=timezone.utc)
        
        diff = now - last_push
        days = diff.days

        if days > 365:
            return f"{Colors.RED}Мертв ({days} дн.){Colors.RESET}"
        elif days > 30:
            return f"{Colors.YELLOW}Спит ({days} дн.){Colors.RESET}"
        else:
            return f"{Colors.GREEN}Активен ({days} дн.){Colors.RESET}"
    except (KeyError, ValueError) as e:
        return f"{Colors.GRAY}Нет данных{Colors.RESET}"

def main():
    if sys.stdin.isatty():
        log_error("Нет входных данных. Используйте пайп: ./fetcher | python analyzer.py")
        sys.exit(1)

    try:
        input_data = sys.stdin.read()
        if not input_data.strip():
            log_error("Пустой входной поток")
            sys.exit(1)
            
        repos = json.loads(input_data)
    except json.JSONDecodeError as e:
        log_error(f"Невалидный JSON: {e}")
        sys.exit(1)

    if not isinstance(repos, list):
        log_error("Ожидается список объектов JSON")
        sys.exit(1)

    now = datetime.now(timezone.utc)

    print(f"\n{Colors.BOLD}=== GitHub Activity Report ==={Colors.RESET}\n")
    print(f"{Colors.GRAY}Время проверки: {now.strftime('%Y-%m-%d %H:%M:%S UTC')}{Colors.RESET}\n")

    for repo in repos:
        name = repo.get('full_name', 'Unknown')
        stars = repo.get('stargazers_count', 0)
        status = analyze_repo(repo, now)
        
        # Форматированный вывод
        print(f"{Colors.BOLD}{name}{Colors.RESET}")
        print(f"  Stars : {stars}")
        print(f"  Status: {status}")
        print("-" * 40)

    sys.exit(0)

if __name__ == "__main__":
    main()