const ALLERGENS = [
  'eggs',
  'peanuts',
  'shellfish',
  'strawberries',
  'tomatoes',
  'chocolate',
  'pollen',
  'cats',
];

export class Allergies {
  constructor(score) {
    this.score = score;
  }

  list() {
    return ALLERGENS.filter((_, index) => this.score & (1 << index));
  }

  allergicTo(allergen) {
    return this.list().includes(allergen);
  }
}