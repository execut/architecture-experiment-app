#!/usr/bin/env bash
# show_tests.sh N — вывести application_contract_test.go с тестами только для задач ≤ N.
# Использование: ./show_tests.sh 5   (показывает тесты 1–5)
set -euo pipefail

N="${1:?Укажи номер задачи, например: ./show_tests.sh 5}"
FILE="integration/application_contract_test.go"

awk -v max="$N" '
function flush_buffer() {
    for (i = 1; i <= nb; i++) print buf[i]
    nb = 0
}

/if maxTaskNo >=/ {
    # извлечь номер задачи из строки вида "if maxTaskNo >= 42 {"
    match($0, /maxTaskNo >= ([0-9]+)/, arr)
    task = arr[1] + 0
    if (task <= max) {
        # задача разрешена: печатаем накопленный преамбул (пустые строки и комментарий)
        flush_buffer()
        print
        print_line = 1
    } else {
        # задача не разрешена: отбрасываем её комментарий и переходим в режим пропуска
        nb = 0
        print_line = 0
    }
    depth = 1
    in_block = 1
    next
}
in_block {
    # подсчитываем вложенность фигурных скобок
    n_open  = gsub(/{/, "&")
    n_close = gsub(/}/, "&")
    depth += n_open - n_close
    if (print_line) print
    if (depth == 0) in_block = 0
    next
}
# строки вне блоков (шапка файла, пустые строки и комментарии между задачами) буферизуем
# и печатаем только если следующая задача разрешена
{ buf[++nb] = $0 }
END { flush_buffer() }
' "$FILE"
