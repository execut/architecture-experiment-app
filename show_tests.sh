#!/usr/bin/env bash
# show_tests.sh N — вывести application_contract_test.go с тестами только для задач ≤ N.
# Использование: ./show_tests.sh 5   (показывает тесты 1–5)
set -euo pipefail

N="${1:?Укажи номер задачи, например: ./show_tests.sh 5}"
FILE="integration/application_contract_test.go"

awk -v max="$N" '
/if maxTaskNo >=/ {
    # извлечь номер задачи из строки вида "if maxTaskNo >= 42 {"
    match($0, /maxTaskNo >= ([0-9]+)/, arr)
    task = arr[1] + 0
    # печатаем строку только если задача разрешена
    print_line = (task <= max)
    depth = 1
    if (print_line) print
    next
}
print_line {
    # подсчитываем вложенность фигурных скобок
    n_open  = gsub(/{/, "&")
    n_close = gsub(/}/, "&")
    depth += n_open - n_close
    print
    if (depth == 0) print_line = 0
    next
}
!print_line {
    n_open  = gsub(/{/, "&")
    n_close = gsub(/}/, "&")
    depth += n_open - n_close
    if (depth == 0) print_line = 1
    next
}
# строки вне блоков печатаем всегда
{ print }
' "$FILE"
