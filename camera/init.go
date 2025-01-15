package camera

import "gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"

// Init met en place une caméra.
func (c *Camera) Init(characterPosX, characterPosY int, height, width int) {
	c.X = characterPosX
	c.Y = characterPosY

	if configuration.Global.CameraMode == Static {
		c.X = configuration.Global.NumTileX
		c.Y = configuration.Global.NumTileY
	} else if configuration.Global.CameraMode == BlockingCamera {
		c.MapSizeX = width - 1
		c.MapSizeY = height - 1
		c.X = configuration.Global.NumTileX / 2
		c.Y = configuration.Global.NumTileY / 2
	}
}
