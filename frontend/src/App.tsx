import { useState, useEffect } from 'react';
import FullCalendar from '@fullcalendar/react';
import dayGridPlugin from '@fullcalendar/daygrid';
import jaLocale from '@fullcalendar/core/locales/ja';
import timeGridPlugin from '@fullcalendar/timegrid';
import type { EventInput } from '@fullcalendar/core';
import './App.css';

// APIから返ってくるイベントの型定義
interface CalendarEvent {
  id: number | string;
  title: string;
  start: string;
  end: string;
}

function App() {
  const [events, setEvents] = useState<EventInput[]>([]);

  useEffect(() => {
    fetch('http://localhost:8080/api/events')
      .then((response) => response.json())
      .then((data: CalendarEvent[]) => {
        const formatted: EventInput[] = data.map((event) => ({
          id: String(event.id), // number|string → string に統一
          title: event.title,
          start: event.start,
          end: event.end,
        }));
        setEvents(formatted);
      })
      .catch((error: unknown) => console.error('Error fetching events:', error));
  }, []);

  return (
     <FullCalendar
        plugins={[dayGridPlugin, timeGridPlugin]}
        initialView="dayGridMonth"
        locales={[jaLocale]}
        locale='ja'
        headerToolbar={{
          left: 'prev,next today',
          center: 'title',
          right: 'dayGridMonth,timeGridWeek',
        }}
        events={events}
      />
  );
}

export default App;