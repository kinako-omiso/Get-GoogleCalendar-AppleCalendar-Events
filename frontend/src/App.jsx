import { useState, useEffect } from 'react';

function App() {
  // 1. 状態（State）の準備
  // 受け取った予定データを保存するための箱を用意します
  const [events, setEvents] = useState([]);

  // 2. 通信処理（Fetch）
  // 画面が開いた瞬間に1回だけ、GoのAPIにデータを要求します
  useEffect(() => {
    // 【ここに処理を書く】
    // fetch('http://localhost:8080/api/events') を使ってデータを取得し、
    // 受け取ったJSONデータを setEvents() に渡して箱の中身を更新する処理を書いてみてください。
    fetch('http://localhost:8080/api/events')
      .then(response => response.json())
      .then(data => setEvents(data))
      .catch(error => console.error('Error fetching events:', error));
  }, []); // 空の配列を渡すことで「初回描画時のみ実行」になります

  // 3. 画面への描画
  // 受け取ったデータを元に、リストを表示します
  return (
    <div style={{ padding: '20px' }}>
      <h1>カレンダー予定一覧</h1>
      <ul>
        {events.map(event => (
          <li key={event.id}>
            <h2>{event.title}</h2>
            <p>開始時間: {event.startTime}</p>
            <p>終了時間: {event.endTime}</p>
          </li>
        ))}
      </ul>
    </div>
  );
}

export default App;