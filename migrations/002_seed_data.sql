-- Insert realistic testing data
INSERT INTO parts (sku, name, unit_cost, unit_of_measure) VALUES
('MOTOR-3D-001', 'High-Torque EV Motor Assembly', 215.00, 'EA'),
('SENSOR-LIDAR-X7', '360 Lidar Sensor Unit', 850.50, 'EA'),
('BATTERY-CELL-4680', 'Lithium-Ion Cylindrical Cell', 12.25, 'EA'),
('CHASSIS-AL-Y', 'Aluminum Die-Cast Chassis Rear', 1400.00, 'EA'),
('SCREEN-OLED-15', '15-inch Center Console Display', 310.00, 'EA');

INSERT INTO bom_items (parent_sku, component_sku, quantity) VALUES
('CHASSIS-AL-Y', 'MOTOR-3D-001', 2.0),
('CHASSIS-AL-Y', 'SENSOR-LIDAR-X7', 1.0),
('CHASSIS-AL-Y', 'SCREEN-OLED-15', 1.0);
