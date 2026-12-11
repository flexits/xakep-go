package services

import "hermes/shared/commands"

type CommandQueueService struct {
	// TODO указатели на объекты зависимостей
}

func NewCommandQueueService() *CommandQueueService {
	return &CommandQueueService{
		// TODO инициализация
	}
}

// GetNextByBeaconId возвращает очередную команду для данного BeaconId.
// Вторым значением вернется false, если команды нет (очередь пуста).
func (c *CommandQueueService) GetNextByBeaconId(id uint16) (commands.Opcode, bool) {
	// TODO забрать команду из хранилища, обратившись к репозиторию
	return commands.CmdTest, true
}
