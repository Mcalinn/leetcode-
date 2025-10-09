
// https://leetcode.com/problems/avoid-flood-in-the-city/?envType=daily-question&envId=2025-10-07

package main

// FenwickTree (BIT) реализация
type FenwickTree struct {
	data []int
	size int
}

// NewFenwickTree инициализирует Fenwick tree заданного размера (0-индексация).
func NewFenwickTree(n int) *FenwickTree {
	return &FenwickTree{
		data: make([]int, n+1), // Внутренне 1-индексация для операций BIT
		size: n,                // Логический размер (от 0 до n-1)
	}
}

// Update добавляет 'val' к элементу по 'idx' (0-индексация).
func (ft *FenwickTree) Update(idx, val int) {
	idx++ // Преобразование в 1-индексацию для BIT
	for idx <= ft.size {
		ft.data[idx] += val
		idx += idx & (-idx)
	}
}

// Query возвращает сумму элементов от 0 до 'idx' (0-индексация).
func (ft *FenwickTree) Query(idx int) int {
	idx++ // Преобразование в 1-индексацию для BIT
	sum := 0
	for idx > 0 {
		sum += ft.data[idx]
		idx -= idx & (-idx)
	}
	return sum
}

// FindNth находит 0-индексированную позицию n-го установленного бита (1-индексированный n_th).
// Например, FindNth(1) найдет индекс первого доступного сухого дня.
func (ft *FenwickTree) FindNth(n_th int) int {
	if n_th <= 0 {
		return -1 // Недействительный или отсутствующий элемент
	}

	bitIdx := 0      // Результирующий 0-индексированный день
	currentSum := 0

	// Определяем наибольшую степень 2, меньшую или равную ft.size
	// Это помогает эффективно перемещаться по BIT.
	maxPowerOf2 := 1
	for maxPowerOf2*2 <= ft.size {
		maxPowerOf2 *= 2
	}

	for maxPowerOf2 > 0 {
		// Проверяем, не превысит ли добавление этого сегмента (bitIdx + maxPowerOf2) n_th
		// и находится ли bitIdx + maxPowerOf2 в пределах допустимых значений.
		if bitIdx+maxPowerOf2 <= ft.size && currentSum+ft.data[bitIdx+maxPowerOf2] < n_th {
			currentSum += ft.data[bitIdx+maxPowerOf2]
			bitIdx += maxPowerOf2
		}
		maxPowerOf2 /= 2
	}
	// bitIdx теперь является наибольшим индексом, для которого Query(bitIdx) < n_th.
	// n-й элемент находится по индексу bitIdx + 1.
	// Если FindNth вызывается для k-го элемента, оно возвращает (k-1)-й индекс в 0-индексированной системе.
	// Чтобы получить правильный 0-индекс k-го элемента, нужно вернуть bitIdx+1.
	// Однако, в контексте FindNth BIT обычно возвращает bitIdx, если это самый левый индекс, для которого Query(bitIdx) >= n_th.
	// Модифицируем: bitIdx - это индекс, после которого идет n_th элемент.
	// Так что bitIdx+1 и будет искомым индексом, если он существует.
	if bitIdx+1 > ft.size { // Если найденный индекс выходит за пределы диапазона
		return -1
	}
	// Удостоверимся, что этот индекс действительно соответствует N-му элементу (т.е. он "активен")
	// Query(bitIdx+1) должен быть равен n_th
	if ft.Query(bitIdx+1) == n_th && ft.Query(bitIdx) == n_th-1 { // Более строгая проверка
		return bitIdx + 1
	}
	
	// Если простой FindNth не сработал, то ищем ближайший активный индекс
	// Этот случай не должен быть достигнут, если BIT поддерживается правильно
	// Но для надежности можно выполнить бинарный поиск
	low, high := 0, ft.size-1
	resIdx := -1
	for low <= high {
		mid := low + (high-low)/2
		if ft.Query(mid) >= n_th {
			resIdx = mid
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return resIdx
}

func avoidFlood(rains []int) []int {
	n := len(rains)
	ans := make([]int, n)

	lastRainDay := make(map[int]int) // lake_id -> последний день (0-индексированный) дождя для этого озера
	ft := NewFenwickTree(n)          // Fenwick tree для управления доступными сухими днями

	for i := 0; i < n; i++ {
		lake := rains[i]

		if lake > 0 {
			// День с дождем над определенным озером
			ans[i] = -1 // Отмечаем как день дождя

			if prevDay, exists := lastRainDay[lake]; exists {
				// Это озеро 'lake' уже было полным. Произойдет наводнение,
				// если мы не осушим его между prevDay и текущим днем 'i'.

				// Нам нужно найти самый ранний сухой день 'j' такой, чтобы prevDay < j < i.
				// Это соответствует поиску (количества сухих дней до prevDay + 1)-го доступного сухого дня.

				// Количество сухих дней до и включая prevDay
				dryDaysBeforePrev := ft.Query(prevDay)

				// Мы хотим найти (dryDaysBeforePrev + 1)-й сухой день.
				// Это первый сухой день *после* prevDay.
				
				// Используем бинарный поиск на Fenwick Tree для поиска j.
				// Ищем наименьший индекс j такой, что Query(j) >= (dryDaysBeforePrev + 1)
				// и при этом j > prevDay.
				dryDayToUse_0_idx := -1
				low, high := prevDay+1, n-1
				for low <= high {
					mid := low + (high-low)/2
					// ft.Query(mid) - количество активных сухих дней до индекса mid
					if ft.Query(mid) >= (dryDaysBeforePrev + 1) {
						dryDayToUse_0_idx = mid
						high = mid - 1
					} else {
						low = mid + 1
					}
				}

				// Если не найден подходящий сухой день, или найденный день слишком поздно
				if dryDayToUse_0_idx == -1 || dryDayToUse_0_idx >= i {
					return []int{}
				}

				ans[dryDayToUse_0_idx] = lake
				ft.Update(dryDayToUse_0_idx, -1) // Отмечаем как использованный в Fenwick tree (вычитаем 1)
			}
			lastRainDay[lake] = i

		} else {
			// День без дождя (rains[i] == 0). Это сухой день.
			ans[i] = 1 // Заполнитель: может быть любым положительным числом согласно задаче.
			ft.Update(i, 1) // Отмечаем 'i' как доступный сухой день в Fenwick tree
		}
	}

	return ans
}