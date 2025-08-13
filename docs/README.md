POST   /message/             :  создаёт сообщение и возвращает его ID
GET    /message/<messageid>  :  возвращает одно сообщение по его ID
GET    /message/             :  возвращает все сообщения
DELETE /message/<messageid>  :  удаляет сообщение по ID
PUT    /message/<messageid>  :  обновляет сообщение по ID
# GET    /tag/<tagname>      :  возвращает список задач с заданным тегом
# GET    /due/<yy>/<mm>/<dd> :  возвращает список задач, запланированных на указанную