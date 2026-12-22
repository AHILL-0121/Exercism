const LETTER_GROUPS = {
  AEIOULNRST: 1,
  DG: 2,
  BCMP: 3,
  FHVWY: 4,
  K: 5,
  JX: 8,
  QZ: 10,
};

const LETTER_VALUES = Object.fromEntries(
  Object.entries(LETTER_GROUPS).flatMap(([letters, value]) =>
    [...letters].map((letter) => [letter, value])
  )
);

export const score = (word) =>
  [...word.toUpperCase()].reduce(
    (total, letter) => total + LETTER_VALUES[letter],
    0
  );