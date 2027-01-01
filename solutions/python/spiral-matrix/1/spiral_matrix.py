def spiral_matrix(size):
    matrix = [[0] * size for _ in range(size)]
    row, col = 0, 0
    row_step, col_step = 0, 1

    for number in range(1, size * size + 1):
        matrix[row][col] = number
        next_row, next_col = row + row_step, col + col_step

        if not (0 <= next_row < size and 0 <= next_col < size) or matrix[next_row][next_col]:
            row_step, col_step = col_step, -row_step

        row += row_step
        col += col_step

    return matrix