<?php


?>

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Test wss server</title>
    <script>
        // Создаем WebSocket соединение
        const socket = new WebSocket('wss://localhost:8086');
        
        // Обработчик успешного открытия соединения
        socket.onopen = function() {
            console.log("Соединение открыто.");
            
            // Посылаем приветственное сообщение
            socket.send("Привет!");
        };
    
        // Обработка входящих сообщений от сервера
        socket.onmessage = function(event) {
            const message = event.data;
            console.log(`Сервер отправил: ${message}`);
        };
    
        // Обработчик закрытия соединения
        socket.onclose = function(event) {
            if (event.wasClean) {
                console.log("Соединение закрыто нормально.");
            } else {
                console.warn("Связь прервана по неизвестной причине");
            }
        };
    
        // Обработчик ошибок
        socket.onerror = function(error) {
            console.error("Ошибка:", error.message);
        };
    </script>
</head>
<body>
    
</body>
</html>