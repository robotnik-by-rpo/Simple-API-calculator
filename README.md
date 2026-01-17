## Простой api калькулятор
Примеры http запроса c методом POST:
1) http://localhost:9091/sample/sum &ndash; операция сложения двух чисел
2) http://localhost:9091/sample/div &ndash; операция деления двух чисел 
3) http://localhost:9091/sample/mul &ndash; операция умножения двух чисел
4) http://localhost:9091/sample/deg &ndash; операция возведения первого числа в степень вторым числом  
5) http://localhost:9091/sample/subt &ndash; операция вычитания из первого числа вторым

## Пример тела запроса
{
    "a":3,
    "b":2
}