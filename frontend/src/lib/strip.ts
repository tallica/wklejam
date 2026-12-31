// nearCards is the first and last index of the cards in view, and of as many
// again on either side, so that a card has its pictures before it scrolls in.
// pitch is from one card's edge to the next one's; 0 when there is no next one.
export function nearCards(
  scrollLeft: number,
  width: number,
  pitch: number,
): [number, number] {
  if (pitch <= 0) return [0, 0];
  const first = Math.floor((scrollLeft - width) / pitch);
  const last = Math.floor((scrollLeft + 2 * width) / pitch);
  return [Math.max(0, first), Math.max(0, last)];
}
