/** "Good morning/afternoon/evening" and "Saturday, 21 November" for the Home header. */
export function greeting(d = new Date()) {
  const h = d.getHours();
  const part = h < 12 ? "morning" : h < 18 ? "afternoon" : "evening";
  const date = d.toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "long" });
  return { hello: `Good ${part}`, date: date.replace(/^(\w+) /, "$1, ") };
}
