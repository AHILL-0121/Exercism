export const countWords = (text) => {
  const words = text.toLowerCase().match(/[a-z0-9]+('[a-z0-9]+)*/g) ?? [];
  const counts = new Map();

  for (const word of words) {
    counts.set(word, (counts.get(word) ?? 0) + 1);
  }

  return Object.fromEntries(counts);
};