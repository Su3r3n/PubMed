package com.example.backendapi.config;

import com.clickhouse.jdbc.ClickHouseDataSource;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.jdbc.datasource.DriverManagerDataSource;

import javax.sql.DataSource;
import java.sql.SQLException;
import java.util.Properties;

@Configuration
public class ClickHouseConfig {

    @Value("${clickhouse.url}")
    private String url;

    @Value("${clickhouse.user}")
    private String user;

    @Value("${clickhouse.password}")
    private String password;

    private DataSource ClickHouseDataSource() throws SQLException {
        Properties properties = new Properties();
        properties.setProperty("user", user);
        properties.setProperty("password", password);
        properties.setProperty("compress", "0");
        properties.setProperty("decompress", "1");
        properties.setProperty("client_name", "biomed-backend-api");
        return new ClickHouseDataSource(url, properties);
    }

    @Bean(name ="clickHouseJdbcTemplate")
    public JdbcTemplate clickHouseJdbcTemplate() throws SQLException {
        return new JdbcTemplate(ClickHouseDataSource());
    }

    @Bean(name ="clickHouseNamedJdbcTemplate")
    public NamedParameterJdbcTemplate clickHouseNamedParameterJdbcTemplate() throws SQLException {
        return new NamedParameterJdbcTemplate(ClickHouseDataSource());
    }
}
