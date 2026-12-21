const WEEKDAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

const START_DAYS = {
  first: 1,
  second: 8,
  third: 15,
  fourth: 22,
  teenth: 13,
};

export const meetup = (year, month, week, weekday) => {
  const start = week === 'last'
    ? new Date(year, month, 0).getDate() - 6
    : START_DAYS[week];

  const startWeekday = new Date(year, month - 1, start).getDay();
  const offset = (WEEKDAYS.indexOf(weekday) - startWeekday + 7) % 7;

  return new Date(year, month - 1, start + offset);
};